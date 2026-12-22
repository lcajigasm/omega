package macos

import (
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/lcajigasm/omega/internal/i18n"
)

func TestClassifyUserTCC(t *testing.T) {
	oldRead, oldDir, oldMajor, oldDBs := canRead, canReadDir, macOSMajor, tccDBs
	t.Cleanup(func() { canRead, canReadDir, macOSMajor, tccDBs = oldRead, oldDir, oldMajor, oldDBs })
	tccDBs = func() []string { return []string{"/user/TCC.db", "/system/TCC.db"} }

	canRead = func(string) error { return nil }
	if got := ClassifyUserTCC(); got != UserTCCReadable {
		t.Fatalf("openable path: got %s", got)
	}

	canRead = func(string) error { return fs.ErrPermission }
	if got := ClassifyUserTCC(); got != UserTCCMissingFDA {
		t.Fatalf("permission denied: got %s", got)
	}

	canRead = func(string) error { return fs.ErrNotExist }
	canReadDir = func(string) error { return nil }
	macOSMajor = func() int { return 15 }
	if got := ClassifyUserTCC(); got != UserTCCSealed {
		t.Fatalf("ENOENT with FDA: got %s", got)
	}

	canReadDir = func(string) error { return fs.ErrPermission }
	macOSMajor = func() int { return 27 }
	if got := ClassifyUserTCC(); got != UserTCCSealed {
		t.Fatalf("ENOENT on macOS 27 without FDA probe: got %s", got)
	}

	macOSMajor = func() int { return 15 }
	if got := ClassifyUserTCC(); got != UserTCCMissingFDA {
		t.Fatalf("ENOENT on older macOS without FDA: got %s", got)
	}
}

func TestPermissionsReportSealedUserTCC(t *testing.T) {
	r := (&Inventory{NoTCC: true, UserTCCKind: UserTCCSealed}).Report("permissions")
	for _, want := range []string{"sealed", "ProtectedSystem", "Privacy_AppBundles", "node"} {
		if !strings.Contains(r, want) {
			t.Errorf("sealed report lacks %q:\n%s", want, r)
		}
	}
	if strings.Contains(r, "needs Full Disk Access") {
		t.Errorf("sealed report must not blame missing FDA:\n%s", r)
	}
}

// fakeTCC serves canned privacy databases through Output.
func fakeTCC(t *testing.T, user, system string, userErr error) {
	t.Helper()
	oldOut, oldDBs, oldExists, oldFound := Output, tccDBs, pathExists, bundleFound
	t.Cleanup(func() { Output, tccDBs, pathExists, bundleFound = oldOut, oldDBs, oldExists, oldFound })
	tccDBs = func() []string { return []string{"/user/TCC.db", "/system/TCC.db"} }
	Output = func(name string, args ...string) ([]byte, error) {
		if name != "sqlite3" {
			return nil, errors.New("unexpected " + name)
		}
		for _, a := range args {
			switch a {
			case "/user/TCC.db":
				return []byte(user), userErr
			case "/system/TCC.db":
				return []byte(system), nil
			}
		}
		return nil, errors.New("no database")
	}
}

func row(fields ...string) string { return strings.Join(fields, "\x1f") + "\n" }

func TestPermissionsFindWhatIsLeftOver(t *testing.T) {
	user := row("kTCCServiceSystemPolicyDocumentsFolder", "/Users/me/Library/Application Support/Claude/claude-code/2.0.14/node", "1", "2", "UNUSED", "1760000000") +
		row("kTCCServiceSystemPolicyDocumentsFolder", "/Users/me/Library/Application Support/Claude/claude-code/2.0.31/node", "1", "2", "UNUSED", "1762000000") +
		row("kTCCServiceSystemPolicyDocumentsFolder", "/opt/homebrew/Cellar/node/24.1.0/bin/node", "1", "2", "UNUSED", "1761000000") +
		row("kTCCServiceAppleEvents", "com.example.Gone", "0", "2", "com.apple.finder", "1750000000") +
		row("kTCCServiceCamera", "com.example.Here", "0", "0", "UNUSED", "0") +
		row("kTCCServiceCamera", "com.apple.FaceTime", "0", "2", "UNUSED", "0")
	system := row("kTCCServiceSystemPolicyAllFiles", "com.example.Nested", "0", "2", "UNUSED", "0")
	fakeTCC(t, user, system, nil)
	pathExists = func(p string) bool { return strings.Contains(p, "2.0.31") || strings.Contains(p, "Cellar") }
	bundleFound = func(b string) bool { return b == "com.example.Nested" }

	perms, noAccess := Permissions(&UserPolicy{}, map[string]App{"com.example.Here": {Name: "Here", Bundle: "com.example.Here"}})
	if noAccess {
		t.Fatal("the user database was readable")
	}
	if len(perms) != 7 {
		t.Fatalf("got %d entries, want 7", len(perms))
	}
	by := map[string]Permission{}
	for _, p := range perms {
		by[p.Client] = p
	}
	old := by["/Users/me/Library/Application Support/Claude/claude-code/2.0.14/node"]
	if !old.Missing || old.Verdict != Disable || old.Why != WhyGone {
		t.Errorf("the node of a removed version should be offered for removal: %+v", old)
	}
	if old.Name != "node 2.0.14" || old.Copies != 3 {
		t.Errorf("name %q copies %d, want node 2.0.14 and 3", old.Name, old.Copies)
	}
	if cur := by["/Users/me/Library/Application Support/Claude/claude-code/2.0.31/node"]; cur.Verdict != Keep || cur.Missing {
		t.Errorf("a binary that exists must stay: %+v", cur)
	}
	if gone := by["com.example.Gone"]; gone.Verdict != Review || gone.Why != WhyNotInstalled || gone.Target != "com.apple.finder" || !gone.Allowed {
		t.Errorf("an app that is gone is for review: %+v", gone)
	}
	if here := by["com.example.Here"]; here.Verdict != Keep || here.Name != "Here" || here.Allowed {
		t.Errorf("installed app (denied): %+v", here)
	}
	if apple := by["com.apple.FaceTime"]; apple.Verdict != Keep {
		t.Errorf("Apple's entries are never offered: %+v", apple)
	}
	if nested := by["com.example.Nested"]; nested.Verdict != Keep || !nested.System {
		t.Errorf("a helper found elsewhere stays: %+v", nested)
	}

	inv := &Inventory{Permissions: perms}
	if n := len(inv.StalePermissions()); n != 2 {
		t.Fatalf("%d stale entries, want 2", n)
	}
	c, err := inv.Resolve("perm-reset:" + old.ID())
	if err != nil {
		t.Fatal(err)
	}
	if c.Manual == "" || strings.Contains(c.Command, "perm-reset") {
		t.Errorf("command %q", c.Command)
	}
	if c.Undo != "" || c.Section != "permissions" {
		t.Errorf("a removed permission cannot be undone: %+v", c)
	}
	report := inv.Report("permissions")
	for _, want := range []string{"7 entries, 2 left over", "MANUAL ONLY", "System Settings",
		`lists 2 different "node" binaries that all still exist`} {
		if !strings.Contains(report, want) {
			t.Errorf("report lacks %q:\n%s", want, report)
		}
	}
}

func TestPermissionsWithoutFullDiskAccess(t *testing.T) {
	fakeTCC(t, "", row("kTCCServiceAccessibility", "/gone/bin/tool", "1", "2", "UNUSED", "0"), errors.New("unable to open database file"))
	pathExists = func(string) bool { return false }
	perms, noAccess := Permissions(&UserPolicy{}, nil)
	if !noAccess {
		t.Fatal("an unreadable user database must be reported")
	}
	if len(perms) != 1 || perms[0].Verdict != Disable {
		t.Fatalf("system entries are still listed: %+v", perms)
	}
	if r := (&Inventory{Permissions: perms, NoTCC: true, UserTCCKind: UserTCCMissingFDA}).Report("permissions"); !strings.Contains(r, "Full Disk Access") {
		t.Errorf("the report must say how to get the rest:\n%s", r)
	}
	if r := (&Inventory{Permissions: perms, NoTCC: true, UserTCCKind: UserTCCMissingFDA}).Report("permissions"); strings.Contains(r, "App Management) are listed") {
		t.Errorf("App Management is per-user, not system-wide:\n%s", r)
	}
	// When BOTH user and system databases are unreadable, the report must not
	// claim there are 0 left over entries.
	if r := (&Inventory{NoTCC: true, NoSystemTCC: true}).Report("permissions"); strings.Contains(r, "0 left over") || !strings.Contains(r, "neither") {
		t.Errorf("report when both DBs are unreadable must not claim 0 left over:\n%s", r)
	}
}

func TestPermissionsFlagDeniedDuplicateBinaries(t *testing.T) {
	user := row("kTCCServiceSystemPolicyDocumentsFolder", "/opt/homebrew/Cellar/node/26.14.0/bin/node", "1", "0", "UNUSED", "1760000000") +
		row("kTCCServiceSystemPolicyDocumentsFolder", "/usr/local/bin/node", "1", "0", "UNUSED", "1761000000")
	fakeTCC(t, user, "", nil)
	pathExists = func(string) bool { return true }
	perms, _ := Permissions(&UserPolicy{}, nil)
	if len(perms) != 2 {
		t.Fatalf("got %d perms, want 2", len(perms))
	}
	for _, p := range perms {
		if p.Verdict != Review || p.Why != WhyDeniedDup {
			t.Errorf("denied duplicate binary should be flagged for review: %+v", p)
		}
	}
}

func TestPermissionRulesKeep(t *testing.T) {
	fakeTCC(t, row("kTCCServiceAccessibility", "/gone/1.2.3/node", "1", "2", "UNUSED", "0"), "", nil)
	pathExists = func(string) bool { return false }
	p := &UserPolicy{}
	if err := p.AddRule("permission-keep", "node"); err != nil {
		t.Fatal(err)
	}
	perms, _ := Permissions(p, nil)
	if perms[0].Verdict != Keep {
		t.Fatalf("the user's rule keeps it: %+v", perms[0])
	}
}

// Installers that keep past versions next to the new one (nvm, Claude Code's
// bundled node) leave one entry per version. The older copies that still
// exist are offered for review, not preselected; the newest one stays, and
// so do copies of other families and of other permissions.
func TestOlderCopiesAreForReview(t *testing.T) {
	cc := "/Users/me/Library/Application Support/Claude/claude-code/"
	nvm := "/Users/me/.nvm/versions/node/"
	docs := "kTCCServiceSystemPolicyDocumentsFolder"
	user := row(docs, cc+"2.0.9/node", "1", "2", "UNUSED", "0") +
		row(docs, cc+"2.0.31/node", "1", "2", "UNUSED", "0") +
		row(docs, cc+"2.0.8/node", "1", "2", "UNUSED", "0") + // gone
		row(docs, nvm+"v20.11.1/bin/node", "1", "2", "UNUSED", "0") +
		row(docs, nvm+"v22.3.0/bin/node", "1", "2", "UNUSED", "0") +
		row(docs, "/opt/homebrew/Cellar/node/24.1.0/bin/node", "1", "2", "UNUSED", "0") +
		row("kTCCServiceSystemPolicyDesktopFolder", cc+"2.0.9/node", "1", "2", "UNUSED", "0") +
		row(docs, "/usr/local/bin/node", "1", "2", "UNUSED", "0")
	fakeTCC(t, user, "", nil)
	pathExists = func(p string) bool { return !strings.Contains(p, "2.0.8") }

	perms, _ := Permissions(&UserPolicy{}, nil)
	got := map[string]string{}
	for _, p := range perms {
		got[ShortService(p.Service)+" "+p.Client] = p.Verdict + "/" + p.Why
	}
	want := map[string]string{
		"SystemPolicyDocumentsFolder " + cc + "2.0.9/node":                      Review + "/" + WhyOlder,
		"SystemPolicyDocumentsFolder " + cc + "2.0.31/node":                     Keep + "/",
		"SystemPolicyDocumentsFolder " + cc + "2.0.8/node":                      Disable + "/" + WhyGone,
		"SystemPolicyDocumentsFolder " + nvm + "v20.11.1/bin/node":              Review + "/" + WhyOlder,
		"SystemPolicyDocumentsFolder " + nvm + "v22.3.0/bin/node":               Keep + "/",
		"SystemPolicyDocumentsFolder /opt/homebrew/Cellar/node/24.1.0/bin/node": Keep + "/",
		"SystemPolicyDesktopFolder " + cc + "2.0.9/node":                        Keep + "/",
		"SystemPolicyDocumentsFolder /usr/local/bin/node":                       Keep + "/",
	}
	for k, w := range want {
		if got[k] != w {
			t.Errorf("%s: got %s, want %s", k, got[k], w)
		}
	}

	p := &UserPolicy{}
	if err := p.AddRule("permission-keep", "node"); err != nil {
		t.Fatal(err)
	}
	perms, _ = Permissions(p, nil)
	for _, x := range perms {
		if x.Why == WhyOlder {
			t.Errorf("the user's rule keeps older copies: %+v", x)
		}
	}
}

func TestNewerVersion(t *testing.T) {
	for _, c := range []struct {
		a, b string
		want bool
	}{{"2.0.31", "2.0.9", true}, {"2.0.9", "2.0.31", false}, {"1.2", "1.2.0", false}, {"1.2.1", "1.2", true}, {"3", "", true}} {
		if got := newerVersion(c.a, c.b); got != c.want {
			t.Errorf("newerVersion(%q, %q) = %v, want %v", c.a, c.b, got, c.want)
		}
	}
}

func TestBinaryName(t *testing.T) {
	for path, want := range map[string]string{
		"/Users/me/.nvm/versions/node/v20.11.1/bin/node":               "node 20.11.1",
		"/opt/homebrew/Cellar/python@3.13/3.13.2/bin/python3.13":       "python3.13 3.13.2",
		"/usr/local/bin/tool":                                          "tool",
		"/Applications/Foo.app/Contents/MacOS/helper":                  "helper (Foo)",
		"/Applications/Foo.app/Contents/MacOS/Foo":                     "Foo",
		"/Users/me/Library/Application Support/X/claude-code/2.1/node": "node 2.1",
	} {
		if got := binaryName(path); got != want {
			t.Errorf("binaryName(%q) = %q, want %q", path, got, want)
		}
	}
}

// A path or unknown schema must not trigger direct SQLite edits.
func TestResetPermissionRejectsUnscopedRows(t *testing.T) {
	sqlite, err := exec.LookPath("sqlite3")
	if err != nil {
		t.Skip("sqlite3 is not installed")
	}
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	i18n.Init("en")
	dir := t.TempDir()
	userDB, systemDB := filepath.Join(dir, "user.db"), filepath.Join(dir, "system.db")
	schema := "create table access (service text, client text, client_type integer, auth_value integer, indirect_object_identifier text, last_modified integer);"
	seed := func(db, rows string) {
		if out, err := exec.Command(sqlite, db, schema+rows).CombinedOutput(); err != nil {
			t.Fatalf("seeding %s: %v %s", db, err, out)
		}
	}
	seed(userDB,
		"insert into access values ('kTCCServiceAppleEvents','com.example.client',0,2,'com.apple.finder',1);"+
			"insert into access values ('kTCCServiceAppleEvents','com.example.client',0,0,'com.apple.mail',2);"+
			"insert into access values ('kTCCServiceSystemPolicyDocumentsFolder','/gone/2.0.14/node',1,2,'UNUSED',1);"+
			"insert into access values ('kTCCServiceSystemPolicyDocumentsFolder','/here/2.0.31/node',1,2,'UNUSED',2);"+
			"insert into access values ('kTCCServiceSystemPolicyDownloadsFolder','/gone/2.0.14/node',1,2,'UNUSED',3);"+
			"insert into access values ('kTCCServiceCamera','com.it''s.quoted',0,2,'UNUSED',4);")
	seed(systemDB, "insert into access values ('kTCCServiceAccessibility','/gone/2.0.14/node',1,2,'UNUSED',5);")

	oldOut, oldDBs := Output, tccDBs
	t.Cleanup(func() { Output, tccDBs = oldOut, oldDBs })
	tccDBs = func() []string { return []string{userDB, systemDB} }
	var ran []string
	Output = func(name string, args ...string) ([]byte, error) {
		ran = append(ran, name)
		switch name {
		case "tccutil":
			return nil, errors.New(`No such bundle identifier`)
		case "killall", "/bin/sh":
			return nil, nil
		case "sqlite3":
			// The system-wide database is read-only for everyone but macOS.
			if len(args) >= 2 && args[0] == systemDB {
				return nil, errors.New("attempt to write a readonly database")
			}
			return exec.Command(sqlite, args...).Output()
		}
		return nil, errors.New("unexpected " + name)
	}
	count := func(db string) string {
		out, _ := exec.Command(sqlite, db, "select count(*) from access").Output()
		return strings.TrimSpace(string(out))
	}

	for _, client := range []string{"/gone/2.0.14/node", "com.it's.quoted"} {
		if err := ResetPermission("Camera", client); err == nil {
			t.Fatal("unscoped reset")
		}
	}
	for _, target := range []string{"com.apple.finder", "com.apple.mail"} {
		entry := Permission{Service: "kTCCServiceAppleEvents", Client: "com.example.client", Target: target}
		if entry.ResetChange().Manual == "" {
			t.Fatal("automatic target reset")
		}
	}
	if ResetPermission("AppleEvents", "com.example.client") == nil || slices.Contains(ran, "tccutil") {
		t.Fatal("attempted broad reset")
	}
	// Exercise the real read-only SQL predicate independently of the schema
	// fallback and of the system-wide database.
	const policies = `
	alter table access add column policy_id integer;
	alter table access add column auth_reason integer;
	insert into access values ('kTCCServiceCamera','com.example.policy',0,2,'UNUSED',1,42,2);
	insert into access values ('kTCCServiceCamera','com.example.managed',0,2,'UNUSED',1,null,6);
	insert into access values ('kTCCServiceCamera','com.example.denied',0,0,'UNUSED',1,null,7);`
	if out, err := exec.Command(sqlite, userDB, policies).CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, out)
	}
	for _, client := range []string{"com.example.policy", "com.example.managed", "com.example.denied"} {
		if err := ResetPermission("Camera", client); !errors.Is(err, errManual) {
			t.Fatalf("%s: %v", client, err)
		}
	}
	if count(userDB) != "9" || count(systemDB) != "1" || slices.Contains(ran, "tccutil") || slices.Contains(ran, "killall") {
		t.Fatal("modified TCC")
	}
}

func TestLeftoversAndApps(t *testing.T) {
	old := Home
	Home = t.TempDir()
	oldOut, oldFound, oldExists, oldRooms, oldARM := Output, bundleFound, pathExists, caskrooms, hostARM
	t.Cleanup(func() {
		Home, Output, bundleFound, pathExists, caskrooms, hostARM = old, oldOut, oldFound, oldExists, oldRooms, oldARM
	})
	lib := filepath.Join(Home, "Library")
	for _, d := range []string{
		"Application Support/com.gone.Editor", "Caches/com.gone.Editor", "Caches/com.here.App.helper", "Caches/com.apple.Safari",
		"Application Support/com.tiny.Thing", "Application Support/Plain Name", "Caches/com.elsewhere.Tool", "Caches/com.here.Other",
	} {
		if err := os.MkdirAll(filepath.Join(lib, d), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	os.MkdirAll(filepath.Join(lib, "Preferences"), 0o755)
	os.WriteFile(filepath.Join(lib, "Preferences", "com.gone.Editor.plist"), []byte("x"), 0o644)
	Output = func(name string, args ...string) ([]byte, error) {
		switch name {
		case "du":
			p := args[len(args)-1]
			switch {
			case strings.Contains(p, "com.tiny"):
				return []byte("12\t" + p), nil
			case strings.HasSuffix(p, ".app"):
				return []byte("204800\t" + p), nil
			}
			return []byte("10240\t" + p), nil
		case "mdls":
			if strings.Contains(args[len(args)-1], "Old") {
				return []byte("2025-01-02 10:00:00 +0000"), nil
			}
			return []byte("(null)"), nil
		}
		return nil, errors.New("unexpected " + name)
	}
	bundleFound = func(b string) bool { return b == "com.elsewhere.Tool" }
	pathExists = func(string) bool { return false }
	installed := map[string]App{
		"com.here.App": {Name: "App", Bundle: "com.here.App", Path: "/Applications/App.app"},
		"com.old.Old":  {Name: "Old", Bundle: "com.old.Old", Path: "/Applications/Old.app"},
		"com.apple.dt": {Name: "Xcode", Bundle: "com.apple.dt", Path: "/Applications/Xcode.app"},
	}

	left := Leftovers(&UserPolicy{}, installed)
	if len(left) != 2 {
		t.Fatalf("leftovers %+v, want com.gone.Editor and com.here.Other", left)
	}
	if left[0].Bundle != "com.gone.Editor" || len(left[0].Paths) != 3 || left[0].Size != 3*10240*1024 || left[0].Vendor {
		t.Errorf("first leftover %+v", left[0])
	}
	if left[1].Bundle != "com.here.Other" || !left[1].Vendor {
		t.Errorf("a leftover of an installed vendor is flagged as shared: %+v", left[1])
	}
	now := time.Date(2026, 11, 10, 12, 0, 0, 0, time.UTC)
	c := left[0].TrashChange(now)
	if strings.Contains(c.Command, "rm ") || !strings.Contains(c.Command, filepath.Join(Home, ".Trash", "com.gone.Editor (omega)")) {
		t.Errorf("leftovers go to the Trash, never rm: %q", c.Command)
	}
	if strings.Count(c.Undo, "mv -n") != 3 {
		t.Errorf("undo puts every path back: %q", c.Undo)
	}

	caskrooms = []string{filepath.Join(Home, "Caskroom")}
	meta := filepath.Join(Home, "Caskroom", "old-app", ".metadata", "1.0", "2026", "Casks")
	os.MkdirAll(meta, 0o755)
	os.WriteFile(filepath.Join(meta, "old-app.json"), []byte(`{"token":"old-app","artifacts":[{"app":["Old.app"]}]}`), 0o644)
	hostARM = false
	apps := Apps(&UserPolicy{}, installed, now)
	if len(apps) != 2 {
		t.Fatalf("Apple's apps are left out: %+v", apps)
	}
	var oldApp AppInfo
	for _, a := range apps {
		if a.Bundle == "com.old.Old" {
			oldApp = a
		} else if a.Verdict != Keep {
			t.Errorf("an app with no usage date is not flagged: %+v", a)
		}
	}
	if oldApp.Verdict != Review || oldApp.Why != WhyUnused || oldApp.Cask != "old-app" || oldApp.Size != 204800*1024 {
		t.Errorf("unused cask app: %+v", oldApp)
	}
	if u := oldApp.UninstallChange(now); u.Command != "brew uninstall --cask 'old-app'" || u.Undo != "brew install --cask 'old-app'" {
		t.Errorf("a cask app is removed through Homebrew: %+v", u)
	}
	manual := AppInfo{App: installed["com.here.App"]}
	if u := manual.UninstallChange(now); !strings.Contains(u.Command, "mv -n '/Applications/App.app' ") || !strings.Contains(u.Undo, "'/Applications/App.app'") {
		t.Errorf("other apps go to the Trash and can come back: %+v", u)
	}
	keep := &UserPolicy{}
	keep.AddRule("app-keep", "Old")
	for _, a := range Apps(keep, installed, now) {
		if a.Verdict != Keep {
			t.Errorf("app-keep rule ignored: %+v", a)
		}
	}
}

func TestHomebrewRevisionedNodeVersions(t *testing.T) {
	if !newerVersion("26.14.0_2", "26.14.0_1") || !newerVersion("26.14.0_1", "26.14.0") || newerVersion("26.14.0", "26.14.0_1") {
		t.Fatal("newerVersion must compare Homebrew revision suffixes")
	}
	if got := binaryName("/opt/homebrew/Cellar/node/26.13.1_4/bin/node"); got != "node 26.13.1_4" {
		t.Fatalf("binaryName = %q, want %q", got, "node 26.13.1_4")
	}
	fam1, v1, ok1 := versionFamily("/opt/homebrew/Cellar/node/26.13.1_2/bin/node")
	fam2, v2, ok2 := versionFamily("/opt/homebrew/Cellar/node/26.13.1_4/bin/node")
	if !ok1 || !ok2 || fam1 != fam2 || v1 != "26.13.1_2" || v2 != "26.13.1_4" {
		t.Fatalf("versionFamily mismatch: (%q,%q,%v) vs (%q,%q,%v)", fam1, v1, ok1, fam2, v2, ok2)
	}

	sys := row("kTCCServiceSystemPolicyAllFiles", "/opt/homebrew/Cellar/node/26.10.0_2/bin/node", "1", "0", "UNUSED", "0") +
		row("kTCCServiceSystemPolicyAllFiles", "/opt/homebrew/Cellar/node/26.13.1_4/bin/node", "1", "2", "UNUSED", "0") +
		row("kTCCServiceSystemPolicyAllFiles", "/opt/homebrew/Cellar/node/26.14.0_2/bin/node", "1", "2", "UNUSED", "0") +
		row("kTCCServiceSystemPolicyAllFiles", "com.apple.Terminal", "0", "2", "UNUSED", "0")
	fakeTCC(t, "", sys, nil)
	oldSIP := sipEnabled
	t.Cleanup(func() { sipEnabled = oldSIP })
	sipEnabled = func() bool { return true }
	pathExists = func(p string) bool { return strings.Contains(p, "26.13.1_4") || strings.Contains(p, "26.14.0_2") }

	perms, _ := Permissions(&UserPolicy{}, map[string]App{"com.apple.Terminal": {Name: "Terminal", Bundle: "com.apple.Terminal"}})
	by := map[string]Permission{}
	for _, p := range perms {
		by[p.Client] = p
	}
	if gone := by["/opt/homebrew/Cellar/node/26.10.0_2/bin/node"]; !gone.Missing || gone.Verdict != Disable || gone.Why != WhyGone || gone.Name != "node 26.10.0_2" {
		t.Errorf("gone revisioned node: %+v", gone)
	}
	if older := by["/opt/homebrew/Cellar/node/26.13.1_4/bin/node"]; older.Verdict != Review || older.Why != WhyOlder || older.Name != "node 26.13.1_4" {
		t.Errorf("older live revisioned node: %+v", older)
	}
	if cur := by["/opt/homebrew/Cellar/node/26.14.0_2/bin/node"]; cur.Verdict != Keep || cur.Name != "node 26.14.0_2" {
		t.Errorf("newest live revisioned node: %+v", cur)
	}
	active := ActiveAppsInService(perms, "SystemPolicyAllFiles")
	if !slices.Contains(active, "Terminal") || !slices.Contains(active, "node 26.14.0_2") {
		t.Errorf("ActiveAppsInService: %v", active)
	}
	inv := &Inventory{Permissions: perms}
	report := inv.Report("permissions")
	for _, want := range []string{"MANUAL ONLY", "node 26.10.0_2", "node 26.13.1_4", "omega mac permissions"} {
		if !strings.Contains(report, want) {
			t.Errorf("report lacks %q:\n%s", want, report)
		}
	}
	if c, err := inv.Resolve("perm-prune"); err != nil || !strings.Contains(c.Command, "mac op perm-prune") {
		t.Errorf("perm-prune resolve: %+v %v", c, err)
	}
}

func TestPruneDeadPermissions(t *testing.T) {
	if _, err := exec.LookPath("sqlite3"); err != nil {
		t.Skip("sqlite3 not installed")
	}
	dir := t.TempDir()
	userDB := filepath.Join(dir, "user.db")
	sysDB := filepath.Join(dir, "sys.db")
	schema := `CREATE TABLE access (service TEXT, client TEXT, client_type INTEGER, auth_value INTEGER, indirect_object_identifier TEXT, last_modified INTEGER);`
	for _, tc := range []struct {
		db, sql string
	}{
		{userDB, schema + `INSERT INTO access VALUES ('kTCCServiceSystemPolicyDocumentsFolder','/opt/homebrew/Cellar/node/26.10.0_1/bin/node',1,2,'UNUSED',0);
			INSERT INTO access VALUES ('kTCCServiceSystemPolicyDesktopFolder','/opt/homebrew/Cellar/node/26.13.1_4/bin/node',1,2,'UNUSED',0);
			INSERT INTO access VALUES ('kTCCServiceSystemPolicyDocumentsFolder','/opt/homebrew/Cellar/node/26.14.0_2/bin/node',1,2,'UNUSED',0);`},
		{sysDB, schema + `INSERT INTO access VALUES ('kTCCServiceSystemPolicyAllFiles','/opt/homebrew/Cellar/node/26.10.0_2/bin/node',1,0,'UNUSED',0);`},
	} {
		if out, err := exec.Command("sqlite3", tc.db, tc.sql).CombinedOutput(); err != nil {
			t.Fatalf("seed %s: %v (%s)", tc.db, err, out)
		}
	}
	oldDBs, oldExists, oldOut, oldSIP := tccDBs, pathExists, Output, sipEnabled
	t.Cleanup(func() { tccDBs, pathExists, Output, sipEnabled = oldDBs, oldExists, oldOut, oldSIP })
	t.Setenv("XDG_STATE_HOME", filepath.Join(dir, "state"))
	tccDBs = func() []string { return []string{userDB, sysDB} }
	pathExists = func(p string) bool {
		if strings.HasPrefix(p, dir) {
			_, err := os.Stat(p)
			return err == nil
		}
		return strings.Contains(p, "26.14.0_2")
	}
	sipEnabled = func() bool { return true }
	Output = func(name string, args ...string) ([]byte, error) {
		if name == "killall" {
			return nil, nil
		}
		return exec.Command(name, args...).Output()
	}

	res := PruneDeadPermissions(&UserPolicy{}, nil, false)
	if len(res.Removed) != 0 || len(res.Manual) != 3 {
		t.Fatalf("%+v", res)
	}
	if left, ok := readTCC(userDB, false); !ok || len(left) != 3 {
		t.Fatal(left)
	}
}

func TestScopedResetVerification(t *testing.T) {
	old, db := Output, tccDBs
	defer func() { Output, tccDBs = old, db }()
	tccDBs = func() []string { return []string{"user", "system"} }
	for _, mode := range []string{"before", "after", "denied", "ok", "managed", "two"} {
		t.Run(mode, func(t *testing.T) {
			ran := false
			Output = func(name string, args ...string) ([]byte, error) {
				if name == "tccutil" {
					ran = true
					if mode == "denied" {
						return nil, errors.New("denied")
					}
					return nil, nil
				}
				if name != "sqlite3" || !slices.Contains(args, "-readonly") {
					t.Fatal(name, args)
				}
				if slices.Contains(args, "system") {
					return nil, nil
				}
				if len(args) == 3 {
					if mode == "managed" {
						return []byte("0"), nil
					}
					return []byte("1"), nil
				}
				if mode == "before" || ran && mode == "after" {
					return nil, errors.New("blocked")
				}
				if ran {
					return nil, nil
				}
				row := "kTCCServiceCamera\x1fmy.app\x1f0\x1f0\x1fUNUSED\x1f0\n"
				if mode == "two" {
					row = strings.ReplaceAll(row, "UNUSED", "one") + strings.ReplaceAll(row, "UNUSED", "two")
				}
				return []byte(row), nil
			}
			xs := []Permission{{Service: "Camera", Client: "my.app"}}
			if r := PrunePermissions(xs, true); ran || len(r.Removed) != 0 || len(r.Candidates) != 1 {
				t.Fatal(r)
			}
			r := PrunePermissions(xs, false)
			if (len(r.Removed) == 1) != (mode == "ok") || (len(r.Unverified) == 1) != (mode == "after" || mode == "before") || (len(r.Failed) == 1) != (mode == "denied") || ran != (mode == "after" || mode == "ok" || mode == "denied") {
				t.Fatal(mode, r)
			}
		})
	}
}

func TestPruneUnavailableVolumeAndReinstall(t *testing.T) {
	old := Output
	defer func() { Output = old }()
	Output = func(name string, args ...string) ([]byte, error) {
		t.Fatalf("unexpected operation %s", name)
		return nil, nil
	}
	for _, path := range []string{"/Volumes/Offline/Tools/app", filepath.Join(t.TempDir(), "tool")} {
		x := Permission{Client: path, IsPath: true, Missing: true, Service: "Camera", Why: WhyGone}
		before := PrunePermissions([]Permission{x}, true)
		if !strings.HasPrefix(path, "/Volumes/") {
			if err := os.WriteFile(path, []byte("reinstalled"), 0700); err != nil {
				t.Fatal(err)
			}
		}
		after := PrunePermissions([]Permission{x}, false)
		if len(before.Manual) != 1 || len(after.Manual) != 1 || len(after.Removed) != 0 {
			t.Fatal(before, after)
		}
	}
}
