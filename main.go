// Command preen cleans, uninstalls, analyzes and monitors a Linux system.
package main

import (
	"fmt"
	"os"
)

var version = "0.1.7"

const usageText = `Preen: clean, uninstall, analyze and monitor Linux.

usage: preen <command> [flags]

  clean       remove caches, logs, old packages and other regenerable files
  uninstall   remove an app and its leftovers (apt, snap, Flatpak, AppImage)
  optimize    run maintenance tasks and check system health
  analyze     show what uses disk space (preen analyze [path])
  status      live system dashboard (--watch)
  purge       remove project build artifacts (node_modules, target, ...)
  installer   remove downloaded installer files
  startup     list or switch off apps that start at login
  history     show what Preen removed
  trash       move paths to the Trash
  version     print version

Every command that removes something accepts --dry-run, --yes and --json.
Run without sudo; Preen asks for your password only for system items.
`

// sandboxMarker exists only inside a Flatpak, where the engine would clean the runtime's files
// instead of the system's. The app runs it on the host.
var sandboxMarker = "/.flatpak-info"

func sandboxed() bool {
	_, err := os.Stat(sandboxMarker)
	return err == nil
}

func main() {
	if sandboxed() {
		fmt.Fprintln(os.Stderr, "preen: refusing to run inside a Flatpak sandbox")
		os.Exit(1)
	}
	if len(os.Args) < 2 {
		fmt.Print(usageText)
		return
	}
	cmds := map[string]func([]string) error{
		"clean": cmdClean, "uninstall": cmdUninstall, "optimize": cmdOptimize, "analyze": cmdAnalyze, "analyse": cmdAnalyze,
		"status": cmdStatus, "purge": cmdPurge, "installer": cmdInstaller, "history": cmdHistory, "trash": cmdTrash, "startup": cmdStartup,
	}
	switch name := os.Args[1]; name {
	case "version", "--version":
		fmt.Println("preen", version)
	case "help", "--help", "-h":
		fmt.Print(usageText)
	case "helper":
		os.Exit(helperMain(os.Args[2:]))
	default:
		fn, ok := cmds[name]
		if !ok {
			fmt.Fprintf(os.Stderr, "preen: unknown command %q\n\n%s", name, usageText)
			os.Exit(2)
		}
		if err := fn(os.Args[2:]); err != nil {
			clearProgress()
			emit(Event{Type: "error", Message: err.Error()})
			fmt.Fprintln(os.Stderr, "preen:", err)
			os.Exit(1)
		}
	}
}
