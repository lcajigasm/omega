package deepclean

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	// recentContainer is how recently a stopped container was used before it is
	// held for review so omega does not remove a container just stopped.
	recentContainer = 24 * time.Hour
	// staleContainer is when an exited container with only a tiny ephemeral
	// writable layer (logs/metadata) is considered safe to prune.
	staleContainer = 14 * 24 * time.Hour
	// smallWritableLayer is the writable-layer cap (10 MB) for stale containers
	// to be treated as safe (volumes are always preserved).
	smallWritableLayer = 10 << 20
	// minBuildCacheReport is the minimum reclaimable build cache size (100 MB)
	// before omega offers to prune build cache older than 7 days.
	minBuildCacheReport = 100 << 20
)

// dockerDFInfo holds volume sizes and reclaimable build cache parsed from a
// single `docker system df -v` call.
type dockerDFInfo struct {
	volumeSizes         map[string]int64
	buildCacheReclaim   int64
	buildCacheCount     int
	buildCacheTotalSize int64
}

// scanDocker lists Docker's objects one by one: the images no container
// uses, the stopped containers, the volumes no container mounts, and stale
// BuildKit build cache. `docker image prune -a` would take every unused image
// together, also one built on this machine that no registry can give back;
// here each says which it is.
//
// Every finding names the local engine it came from (Docker, Podman,
// OrbStack); remote contexts are refused before any daemon is contacted.
func scanDocker(ctx context.Context, now time.Time) ([]Finding, error) {
	engine, e := LocalEngine(ctx)
	if e != nil {
		return nil, e
	}
	found, err := scanEngine(ctx, now)
	for i := range found {
		found[i].Engine = engine
	}
	return found, err
}

func scanEngine(ctx context.Context, now time.Time) ([]Finding, error) {
	if _, err := command(ctx, "", "docker", "info", "--format", "{{.ServerVersion}}"); err != nil {
		return nil, fmt.Errorf("docker: the daemon does not answer, so its images, containers and volumes were not looked at")
	}

	// Fetch df -v, volume list, image list, and container list concurrently.
	var (
		dfInfo  dockerDFInfo
		psOut   string
		psErr   error
		imgOut  string
		imgErr  error
		volumes []string
		volErr  error
		wg      sync.WaitGroup
	)
	wg.Add(4)
	go func() {
		defer wg.Done()
		dfInfo = readDockerDF(ctx)
	}()
	go func() {
		defer wg.Done()
		psOut, psErr = command(ctx, "", "docker", "ps", "-a", "-q", "--no-trunc")
	}()
	go func() {
		defer wg.Done()
		imgOut, imgErr = command(ctx, "", "docker", "image", "ls", "-q", "--no-trunc")
	}()
	go func() {
		defer wg.Done()
		volumes, volErr = UnusedVolumes(ctx)
	}()
	wg.Wait()

	if psErr != nil {
		return nil, psErr
	}

	var found []Finding
	used := map[string]bool{}
	mounted := map[string]bool{}

	// Containers first: the images they use are kept.
	if ids := strings.Fields(psOut); len(ids) > 0 {
		info, err := command(ctx, "", "docker", append([]string{"container", "inspect", "--size", "--format",
			"{{.Id}}\t{{.Image}}\t{{.State.Status}}\t{{.Name}}\t{{.State.FinishedAt}}\t{{.SizeRw}}\t{{.Config.Image}}\t{{.Created}}\t{{range .Mounts}}{{if eq .Type \"volume\"}}{{.Name}},{{end}}{{end}}"}, ids...)...)
		if err != nil {
			return nil, err
		}
		for _, line := range strings.Split(strings.TrimSpace(info), "\n") {
			p := strings.Split(line, "\t")
			if len(p) < 7 {
				continue
			}
			used[p[1]] = true
			if len(p) > 8 {
				for _, v := range strings.Split(p[8], ",") {
					if v != "" {
						mounted[v] = true
					}
				}
			}
			status := p[2]
			if status == "running" || status == "paused" || status == "restarting" {
				continue
			}
			name := strings.TrimPrefix(p[3], "/")
			rw, _ := strconv.ParseInt(p[5], 10, 64)
			f := Finding{
				ID: id(KindDockerContainer, p[0]), Category: CatDocker, Kind: KindDockerContainer,
				Title: "container " + name + " (" + p[6] + ", " + status + ")", Ref: p[0], Size: rw,
				Action: "docker container rm " + name,
			}
			var age time.Duration
			hasAge := false
			if t, err := time.Parse(time.RFC3339Nano, p[4]); err == nil && t.Year() > 1 {
				f.LastUsed = t
				age = now.Sub(t)
				hasAge = true
				f.Reasons = append(f.Reasons, "stopped "+ago(age))
			} else if len(p) >= 8 {
				if t, err := time.Parse(time.RFC3339Nano, p[7]); err == nil && t.Year() > 1 {
					f.LastUsed = t
					age = now.Sub(t)
					hasAge = true
					f.Reasons = append(f.Reasons, "created "+ago(age)+" (never started)")
				}
			}

			switch {
			case status == "dead":
				f.Verdict = Safe
				f.Reasons = append(f.Reasons, "container is dead and cannot be restarted (its volumes stay)")
			case hasAge && age < recentContainer:
				f.Verdict = Review
				f.Reasons = append(f.Reasons, "stopped in the last day: it may still be restarted with docker start")
			case rw == 0:
				f.Verdict = Safe
				f.Reasons = append(f.Reasons, "it changed nothing inside itself: docker run makes it again")
			case hasAge && age >= staleContainer && rw < smallWritableLayer:
				f.Verdict = Safe
				f.Reasons = append(f.Reasons, fmt.Sprintf("old stopped container with a tiny writable layer (%s); its volumes stay", humanBytes(rw)))
			default:
				f.Verdict = Review
				f.Reasons = append(f.Reasons, fmt.Sprintf("wrote %s inside its writable layer; removing loses that (its volumes stay)", humanBytes(rw)))
			}
			found = append(found, f)
		}
	}

	// Images no container uses.
	if imgErr != nil {
		return found, imgErr
	}
	ids := uniq(strings.Fields(imgOut))
	if len(ids) > 0 {
		info, err := command(ctx, "", "docker", append([]string{"image", "inspect", "--format",
			"{{.Id}}\t{{.Size}}\t{{len .RepoDigests}}\t{{join .RepoTags \",\"}}\t{{.Created}}\t{{join .RootFS.Layers \",\"}}"}, ids...)...)
		if err != nil {
			return found, err
		}
		for _, line := range strings.Split(strings.TrimSpace(info), "\n") {
			p := strings.Split(line, "\t")
			if len(p) < 5 || used[p[0]] {
				continue
			}
			size, _ := strconv.ParseInt(p[1], 10, 64)
			digests, _ := strconv.Atoi(p[2])
			tags := p[3]
			name := tags
			if name == "" {
				name = "<none> " + short(strings.TrimPrefix(p[0], "sha256:"))
			}
			f := Finding{
				ID: id(KindDockerImage, p[0]), Category: CatDocker, Kind: KindDockerImage,
				Title: "image " + name, Ref: p[0], Size: size,
				Action: "docker image rm " + short(strings.TrimPrefix(p[0], "sha256:")),
			}
			if t, err := time.Parse(time.RFC3339Nano, p[4]); err == nil {
				f.LastUsed = t
				f.Reasons = append(f.Reasons, "created "+ago(now.Sub(t))+"; no container uses it")
			}
			if len(p) > 5 {
				f.Reasons = append(f.Reasons, "layers "+p[5])
			}
			switch {
			case tags == "":
				f.Verdict = Safe
				f.Reasons = append(f.Reasons, "dangling: no name points to it any more")
			case digests > 0:
				f.Verdict = Safe
				f.Reasons = append(f.Reasons, "it came from a registry: docker pull "+strings.Split(tags, ",")[0]+" brings it back")
			default:
				f.Verdict = Review
				f.Reasons = append(f.Reasons, "built on this machine: no registry has it, getting it back means building it again")
			}
			found = append(found, f)
		}
	}

	// Volumes no container mounts: they can hold a database, so never safe.
	if volErr != nil {
		return found, volErr
	}
	if vols := volumes; len(vols) > 0 {
		for _, v := range vols {
			if mounted[v] {
				continue
			}
			found = append(found, Finding{
				ID: id(KindDockerVolume, v), Category: CatDocker, Kind: KindDockerVolume,
				Title: "volume " + v, Ref: v, Size: dfInfo.volumeSizes[v], Verdict: Review,
				Reasons: []string{"no container mounts it, running or stopped", "persistent data: a volume can hold a database or the only copy of some data, so it is never removed by default"},
				Action:  "docker volume rm " + v,
			})
		}
	}

	// Stale BuildKit build cache (pruning only entries unused for 7+ days).
	if dfInfo.buildCacheReclaim >= minBuildCacheReport {
		found = append(found, Finding{
			ID:       id(KindDockerBuildCache, "build-cache"),
			Category: CatDocker,
			Kind:     KindDockerBuildCache,
			Title:    fmt.Sprintf("Docker build cache (%d entries)", dfInfo.buildCacheCount),
			Ref:      "until=168h",
			Size:     dfInfo.buildCacheReclaim,
			Verdict:  Safe,
			Reasons: []string{
				fmt.Sprintf("%s reclaimable out of %s total build cache", humanBytes(dfInfo.buildCacheReclaim), humanBytes(dfInfo.buildCacheTotalSize)),
				"prunes only cached build layers unused for more than 7 days; recent builds stay warm",
			},
			Action: "docker builder prune -f --filter until=168h",
		})
	}
	return found, nil
}

// readDockerDF reads volume sizes and BuildKit build cache stats from a single
// `docker system df -v --format '{{json .}}'` call.
func readDockerDF(ctx context.Context) dockerDFInfo {
	res := dockerDFInfo{volumeSizes: map[string]int64{}}
	raw, err := command(ctx, "", "docker", "system", "df", "-v", "--format", "{{json .}}")
	if err != nil {
		return res
	}
	var df struct {
		Volumes []struct {
			Name string
			Size string
		}
		BuildCache []struct {
			Size  string
			InUse bool
		}
	}
	if json.Unmarshal([]byte(strings.TrimSpace(raw)), &df) != nil {
		return res
	}
	for _, v := range df.Volumes {
		res.volumeSizes[v.Name] = ParseSize(v.Size)
	}
	for _, bc := range df.BuildCache {
		sz := ParseSize(bc.Size)
		res.buildCacheTotalSize += sz
		if !bc.InUse {
			res.buildCacheReclaim += sz
			res.buildCacheCount++
		}
	}
	return res
}

// ParseSize reads the sizes Docker prints: 119.5MB, 2.1GB, 0B, 512kB.
func ParseSize(s string) int64 {
	s = strings.TrimSpace(s)
	units := []struct {
		suffix string
		mult   float64
	}{{"TB", 1e12}, {"GB", 1e9}, {"MB", 1e6}, {"kB", 1e3}, {"KB", 1e3}, {"B", 1}}
	for _, u := range units {
		if n, ok := strings.CutSuffix(s, u.suffix); ok {
			v, err := strconv.ParseFloat(strings.TrimSpace(n), 64)
			if err != nil {
				return 0
			}
			return int64(v * u.mult)
		}
	}
	return 0
}

func humanBytes(b int64) string {
	switch {
	case b >= 1<<30:
		return fmt.Sprintf("%.1f GB", float64(b)/(1<<30))
	case b >= 1<<20:
		return fmt.Sprintf("%.1f MB", float64(b)/(1<<20))
	case b >= 1<<10:
		return fmt.Sprintf("%.0f KB", float64(b)/(1<<10))
	default:
		return fmt.Sprintf("%d B", b)
	}
}

func uniq(in []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, s := range in {
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	return out
}

// UnusedVolumes lists volumes with no references, including stopped containers.
func UnusedVolumes(ctx context.Context) ([]string, error) {
	if _, e := LocalEngine(ctx); e != nil {
		return nil, e
	}
	out, err := command(ctx, "", "docker", "volume", "ls", "-q", "--filter", "dangling=true")
	if err != nil {
		return nil, err
	}
	return strings.Fields(out), nil
}
