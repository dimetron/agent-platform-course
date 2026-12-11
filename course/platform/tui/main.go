// platform-tui is a terminal front end for bootstrap/bootstrap.sh: a form for the choices, the
// bootstrap output while it runs, then the ArgoCD Applications until they are Synced and Healthy.
// It holds no install logic of its own. Start it with bootstrap/bootstrap-tui.sh.
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/term"
)

func osEnviron() []string { return os.Environ() }

func main() {
	watch := flag.Bool("watch", false, "skip the install and show the Applications of a cluster that exists")
	cluster := flag.String("cluster", os.Getenv("CLUSTER"), "kind cluster name (default platform)")
	flag.Parse()

	root := platformRoot()
	envFile := os.Getenv("ENV_FILE")
	if envFile == "" {
		envFile = filepath.Join(root, ".env")
	}
	if !term.IsTerminal(os.Stdout.Fd()) || !term.IsTerminal(os.Stdin.Fd()) {
		fmt.Fprintln(os.Stderr, "platform-tui needs a terminal. In a script or a pipe use ./bootstrap/bootstrap.sh (same variables).")
		os.Exit(2)
	}
	final, err := tea.NewProgram(newModel(root, loadEnvironment(envFile), *cluster, *watch)).Run()
	if err != nil {
		fmt.Fprintln(os.Stderr, "platform-tui:", err)
		os.Exit(1)
	}
	m, _ := final.(model)
	m.cancel()
	switch {
	case m.failed:
		for _, l := range m.lines[max(0, len(m.lines)-25):] {
			fmt.Println(l)
		}
		fmt.Fprintln(os.Stderr, "\nbootstrap.sh failed:", m.runErr)
		os.Exit(1)
	case m.finished:
		fmt.Printf("The Platform is installed: %d Applications Synced and Healthy.\n\n%s", len(m.apps), m.summary())
	case m.stage == stageWatch:
		fmt.Printf("ArgoCD is still installing (%d of %d Applications ready). Look again with:\n  ./bootstrap/bootstrap-tui.sh --watch\n",
			countReady(m.apps), len(m.apps))
	}
}
