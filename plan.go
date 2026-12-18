package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

// A dry run saves what it showed as a plan; `--yes --from-plan <id>` applies exactly
// that list instead of scanning again, so nothing the user did not review is removed.

const planMaxAge = 24 * time.Hour

// guard names the running app that holds an item. It is checked when scanning and
// again before a saved plan is applied.
type guard struct {
	Who     string   `json:"who"`
	Lock    string   `json:"lock,omitempty"`    // Chromium-style SingletonLock symlink
	Procs   []string `json:"procs,omitempty"`   // process names
	Cmdline string   `json:"cmdline,omitempty"` // substring of a process command line
}

func (g *guard) held() bool {
	return g != nil && (g.Lock != "" && lockedBy(g.Lock) || len(g.Procs) > 0 && running(g.Procs...) || g.Cmdline != "" && runningCmdline(g.Cmdline))
}

// hold attaches g to it and disables it while g's app is running.
func hold(it *Item, g guard) *Item {
	if it == nil {
		return nil
	}
	it.guard = &g
	if g.held() {
		it.Disabled, it.Selected, it.Busy, it.Note = true, false, g.Who, "close "+g.Who+" first"
	}
	return it
}

type savedItem struct {
	Item
	Action string `json:"action,omitempty"`
	Guard  *guard `json:"guard,omitempty"`
}

type savedPlan struct {
	Cmd   string      `json:"cmd"`
	Time  time.Time   `json:"time"`
	Items []savedItem `json:"items"`
}

func plansDir() string { return filepath.Join(stateDir(), "plans") }

// scan runs the command's scan, or loads the plan named by --from-plan.
func (o *opts) scan(cmd string, fresh func() []*Item) ([]*Item, error) {
	o.planable = true
	if o.fromPlan == "" {
		return fresh(), nil
	}
	return loadPlan(cmd, o.fromPlan)
}

// savePlan writes items to a new plan file and returns its id ("" when a plan cannot hold them).
func savePlan(cmd string, items []*Item) (string, error) {
	p := savedPlan{Cmd: cmd, Time: time.Now()}
	for _, it := range items {
		if it.apply != nil {
			return "", nil // code cannot be saved; applying will scan again
		}
		p.Items = append(p.Items, savedItem{Item: *it, Action: it.action, Guard: it.guard})
	}
	if err := os.MkdirAll(plansDir(), 0o700); err != nil {
		return "", err
	}
	old, _ := filepath.Glob(filepath.Join(plansDir(), "*.json"))
	for _, f := range old {
		if st, err := os.Stat(f); err == nil && time.Since(st.ModTime()) > planMaxAge {
			os.Remove(f)
		}
	}
	b, err := json.Marshal(p)
	if err != nil {
		return "", err
	}
	id := cmd + "-" + newRunID()
	return id, os.WriteFile(filepath.Join(plansDir(), id+".json"), b, 0o600)
}

// loadPlan reads a saved plan. The file is treated as untrusted: system items may only
// name argument-free helper actions (which re-check the system themselves), the
// whitelist is applied again, and every path still goes through safe.Remove or safe.Trash.
func loadPlan(cmd, id string) ([]*Item, error) {
	stamp, ok := strings.CutPrefix(id, cmd+"-")
	if !ok || stamp == "" || strings.Trim(stamp, "0123456789abcdefghijklmnopqrstuvwxyz") != "" {
		return nil, fmt.Errorf("%q is not a %s plan", id, cmd)
	}
	f := filepath.Join(plansDir(), id+".json")
	st, err := os.Lstat(f)
	if err != nil {
		return nil, errors.New("the scan results are gone; scan again")
	}
	sys, _ := st.Sys().(*syscall.Stat_t)
	if !st.Mode().IsRegular() || st.Mode().Perm()&0o022 != 0 || sys == nil || int(sys.Uid) != os.Getuid() {
		return nil, fmt.Errorf("refusing plan %s: not a private file owned by you", f)
	}
	b, err := os.ReadFile(f)
	if err != nil {
		return nil, err
	}
	var p savedPlan
	if err := json.Unmarshal(b, &p); err != nil {
		return nil, fmt.Errorf("plan %s is damaged: %w", f, err)
	}
	if p.Cmd != cmd {
		return nil, fmt.Errorf("%q is not a %s plan", id, cmd)
	}
	if time.Since(p.Time) > planMaxAge {
		return nil, errors.New("these scan results are more than a day old; scan again")
	}
	wl, err := loadWhitelist()
	if err != nil {
		return nil, err
	}
	var items []*Item
	for _, s := range p.Items {
		it := s.Item
		if whitelisted(wl, it.ID) {
			continue
		}
		if it.Root {
			if s.Action == "" || strings.Contains(s.Action, ":") || helperActions[s.Action] == nil {
				return nil, fmt.Errorf("refusing plan %s: unknown system action %q", f, s.Action)
			}
			it.action = s.Action
		} else {
			kept := it.Entries[:0:0]
			for _, e := range it.Entries {
				if !whitelisted(wl, filepath.Clean(e.Path)) {
					kept = append(kept, e)
				}
			}
			if len(kept) == 0 {
				continue
			}
			if len(kept) != len(it.Entries) {
				it.Entries, it.Bytes = kept, sum(kept)
			}
		}
		if s.Guard != nil {
			if it.Busy != "" { // held at scan time; the app may be closed now
				it.Disabled, it.Busy, it.Note = false, "", ""
			}
			hold(&it, *s.Guard)
		}
		items = append(items, &it)
	}
	return items, nil
}
