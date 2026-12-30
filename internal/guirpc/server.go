package guirpc

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"sync"

	"github.com/lcajigasm/omega/internal/display"
	"github.com/lcajigasm/omega/internal/gui"
	"github.com/lcajigasm/omega/internal/guiapp"
	"github.com/lcajigasm/omega/internal/secrets"
)

// Server reads requests from in, writes responses and events to out.
type Server struct {
	App *guiapp.App
	In  io.Reader
	Out io.Writer

	mu  sync.Mutex
	enc *json.Encoder
}

// Run serves until in closes. It wires App's emit to push "omega" events.
func (s *Server) Run() error {
	s.enc = json.NewEncoder(s.Out)
	s.App.SetEmit(func(m gui.Message) {
		if err := s.encode(Envelope{Kind: "event", Name: "omega", Data: mustJSON(m)}); err != nil {
			fmt.Fprintf(os.Stderr, "guirpc: encode event: %v\n", err)
		}
	})
	s.App.SetQuit(func() {})

	sc := bufio.NewScanner(s.In)
	sc.Buffer(make([]byte, 0, 64*1024), 16*1024*1024)

	var (
		wg       sync.WaitGroup
		errMu    sync.Mutex
		writeErr error
	)
	setWriteErr := func(err error) {
		errMu.Lock()
		if writeErr == nil {
			writeErr = err
		}
		errMu.Unlock()
	}

	for sc.Scan() {
		line := sc.Bytes()
		if len(line) == 0 {
			continue
		}
		var env Envelope
		if err := json.Unmarshal(line, &env); err != nil {
			wg.Wait()
			return fmt.Errorf("parse request: %w", err)
		}
		if env.Kind != "req" || env.Method == "" {
			continue
		}
		// Dispatch concurrently so long-running calls (DiskTree, RunTool,
		// Check, Start) never block StopTool, Stop, Monitor, or Confirm.
		wg.Add(1)
		go func(req Envelope) {
			defer wg.Done()
			result, err := dispatch(s.App, req.Method, req.Params)
			var errMsg string
			if err != nil {
				errMsg = err.Error()
				result = nil
			}
			if err := s.encode(mustRes(req.ID, result, errMsg)); err != nil {
				setWriteErr(fmt.Errorf("encode response id=%d: %w", req.ID, err))
			}
		}(env)
	}
	wg.Wait()
	if err := sc.Err(); err != nil {
		return err
	}
	return writeErr
}

func (s *Server) encode(env Envelope) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.enc.Encode(env)
}

func mustJSON(v any) json.RawMessage {
	b, err := json.Marshal(v)
	if err != nil {
		return json.RawMessage("null")
	}
	return json.RawMessage(display.SafeText(secrets.Scrub(string(b))))
}

func mustRes(id int, result any, errMsg string) Envelope {
	env := Envelope{Kind: "res", ID: id, Error: errMsg}
	if errMsg == "" {
		if result == nil {
			env.Result = json.RawMessage("null")
		} else {
			env.Result = mustJSON(result)
		}
	}
	return env
}

// dispatch runs one App method. params is a JSON array of arguments, matching
// the Wails frontend's call(method, ...args) shape.
func dispatch(a *guiapp.App, method string, params json.RawMessage) (any, error) {
	args := []json.RawMessage{}
	if len(params) > 0 && string(params) != "null" {
		if err := json.Unmarshal(params, &args); err != nil {
			return nil, fmt.Errorf("params: %w", err)
		}
	}
	arg := func(i int, dst any) error {
		if i >= len(args) {
			return fmt.Errorf("%s: missing arg %d", method, i)
		}
		return json.Unmarshal(args[i], dst)
	}

	switch method {
	case "Info":
		return a.Info(), nil
	case "Session":
		return a.Session(), nil
	case "Settings":
		return a.Settings()
	case "SetSetting":
		var key, value string
		if err := arg(0, &key); err != nil {
			return nil, err
		}
		if err := arg(1, &value); err != nil {
			return nil, err
		}
		return nil, a.SetSetting(key, value)
	case "Models":
		return a.Models()
	case "SetModel":
		var choice string
		if err := arg(0, &choice); err != nil {
			return nil, err
		}
		return nil, a.SetModel(choice)
	case "Steps":
		return a.Steps()
	case "Routines":
		return a.Routines()
	case "SaveRoutine":
		var name string
		var ids, stopOnFail, days []string
		var onlyBelow float64
		if err := arg(0, &name); err != nil {
			return nil, err
		}
		if err := arg(1, &ids); err != nil {
			return nil, err
		}
		if err := arg(2, &stopOnFail); err != nil {
			return nil, err
		}
		if err := arg(3, &onlyBelow); err != nil {
			return nil, err
		}
		if err := arg(4, &days); err != nil {
			return nil, err
		}
		return nil, a.SaveRoutine(name, ids, stopOnFail, onlyBelow, days)
	case "SkipStep":
		var id string
		var skip bool
		if err := arg(0, &id); err != nil {
			return nil, err
		}
		if err := arg(1, &skip); err != nil {
			return nil, err
		}
		return nil, a.SkipStep(id, skip)
	case "Check":
		return a.Check(), nil
	case "Monitor":
		return a.Monitor(), nil
	case "DiskTree":
		var folder string
		var depth, limit int
		var all bool
		if len(args) > 0 {
			if err := arg(0, &folder); err != nil {
				return nil, err
			}
		}
		if len(args) > 1 {
			if err := arg(1, &depth); err != nil {
				return nil, err
			}
		}
		if len(args) > 2 {
			if err := arg(2, &limit); err != nil {
				return nil, err
			}
		}
		if len(args) > 3 {
			if err := arg(3, &all); err != nil {
				return nil, err
			}
		}
		return a.DiskTree(folder, depth, limit, all)
	case "DiskTreeTrash":
		var paths []string
		var dryRun bool
		if err := arg(0, &paths); err != nil {
			return nil, err
		}
		if len(args) > 1 {
			if err := arg(1, &dryRun); err != nil {
				return nil, err
			}
		}
		return a.DiskTreeTrash(paths, dryRun)
	case "Runs":
		return a.Runs()
	case "RunText":
		var name string
		if err := arg(0, &name); err != nil {
			return nil, err
		}
		return a.RunText(name)
	case "Notes":
		return a.Notes(), nil
	case "ClearNotes":
		return nil, a.ClearNotes()
	case "Tools":
		return a.Tools(), nil
	case "RunTool":
		var id, argv string
		if err := arg(0, &id); err != nil {
			return nil, err
		}
		if len(args) > 1 {
			if err := arg(1, &argv); err != nil {
				return nil, err
			}
		}
		return a.RunTool(id, argv)
	case "StopTool":
		a.StopTool()
		return nil, nil
	case "Skills":
		return a.Skills()
	case "SkillAction":
		var action, name, argv string
		if err := arg(0, &action); err != nil {
			return nil, err
		}
		if err := arg(1, &name); err != nil {
			return nil, err
		}
		if len(args) > 2 {
			if err := arg(2, &argv); err != nil {
				return nil, err
			}
		}
		return a.SkillAction(action, name, argv)
	case "Configure":
		return a.Configure(), nil
	case "ConfigureApply":
		var id, value string
		if err := arg(0, &id); err != nil {
			return nil, err
		}
		if len(args) > 1 {
			if err := arg(1, &value); err != nil {
				return nil, err
			}
		}
		return a.ConfigureApply(id, value)
	case "ConfigureEnforce":
		return a.ConfigureEnforce()
	case "Agents":
		return a.Agents()
	case "AgentEnd":
		var what, id string
		if err := arg(0, &what); err != nil {
			return nil, err
		}
		if err := arg(1, &id); err != nil {
			return nil, err
		}
		return a.AgentEnd(what, id)
	case "Providers":
		return a.Providers()
	case "SaveSetup":
		var provider, key, baseURL string
		if err := arg(0, &provider); err != nil {
			return nil, err
		}
		if len(args) > 1 {
			if err := arg(1, &key); err != nil {
				return nil, err
			}
		}
		if len(args) > 2 {
			if err := arg(2, &baseURL); err != nil {
				return nil, err
			}
		}
		return a.SaveSetup(provider, key, baseURL)
	case "CompareModels":
		var specs []string
		var dry bool
		if err := arg(0, &specs); err != nil {
			return nil, err
		}
		if err := arg(1, &dry); err != nil {
			return nil, err
		}
		return a.CompareModels(specs, dry)
	case "ApplyReviewed":
		var ticket string
		if err := arg(0, &ticket); err != nil {
			return nil, err
		}
		return a.ApplyReviewed(ticket)
	case "Start":
		var task, prompt string
		var dryRun bool
		if err := arg(0, &task); err != nil {
			return nil, err
		}
		if len(args) > 1 {
			if err := arg(1, &prompt); err != nil {
				return nil, err
			}
		}
		if len(args) > 2 {
			if err := arg(2, &dryRun); err != nil {
				return nil, err
			}
		}
		return a.Start(task, prompt, dryRun)
	case "Send":
		var text string
		if err := arg(0, &text); err != nil {
			return nil, err
		}
		return nil, a.Send(text)
	case "Confirm":
		var id int
		var decision string
		if err := arg(0, &id); err != nil {
			return nil, err
		}
		if err := arg(1, &decision); err != nil {
			return nil, err
		}
		return nil, a.Confirm(id, decision)
	case "Choose":
		var id int
		var picks []string
		if err := arg(0, &id); err != nil {
			return nil, err
		}
		if err := arg(1, &picks); err != nil {
			return nil, err
		}
		return nil, a.Choose(id, picks)
	case "Password":
		var id int
		var secret string
		if err := arg(0, &id); err != nil {
			return nil, err
		}
		if len(args) > 1 {
			if err := arg(1, &secret); err != nil {
				return nil, err
			}
		}
		return nil, a.Password(id, secret)
	case "SetMode":
		var mode string
		if err := arg(0, &mode); err != nil {
			return nil, err
		}
		return a.SetMode(mode)
	case "Stop":
		a.Stop()
		return nil, nil
	case "Busy":
		return a.Busy(), nil
	case "Closing":
		return a.Closing(), nil
	case "Quit":
		a.Quit()
		return nil, nil
	case "Shutdown":
		a.Shutdown()
		return nil, nil
	default:
		return nil, fmt.Errorf("unknown method: %s", method)
	}
}
