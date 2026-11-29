// kubecontext is a small interactive Kubernetes context switcher.
// It loads all contexts from the kubeconfig, lets the user pick one
// via a Charm huh form, and persists the change like kubectl does.
//
// Usage:
//
//	kubecontext            # interactive switcher
//	kubecontext -list      # print all contexts (current one marked)
//	kubecontext -current   # print the current context only
//	kubecontext -json      # print all contexts as JSON
package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"sort"

	"github.com/charmbracelet/huh"
	"k8s.io/client-go/tools/clientcmd"
)

var (
	version = "dev" // overridden via -ldflags "-X main.version=..."

	listOnly    bool
	showCurrent bool
	showVersion bool
	exportJSON  bool
)

// contextInfo is the JSON representation of a single kubeconfig context.
// A struct (not a map) keeps field order stable across runs.
type contextInfo struct {
	Name    string `json:"name"`
	Cluster string `json:"cluster"`
	User    string `json:"user"`
	Current bool   `json:"current"`
}

func init() {
	// Long form and shorthand bound to the same variable.
	flag.BoolVar(&listOnly, "list", false, "print all contexts and exit (non-interactive)")
	flag.BoolVar(&listOnly, "l", false, "shorthand for -list")

	flag.BoolVar(&showCurrent, "current", false, "print the current context and exit")
	flag.BoolVar(&showCurrent, "c", false, "shorthand for -current")

	flag.BoolVar(&showVersion, "version", false, "print version and exit")
	flag.BoolVar(&showVersion, "v", false, "shorthand for -version")

	flag.BoolVar(&exportJSON, "json", false, "print all contexts as JSON and exit")
	flag.BoolVar(&exportJSON, "j", false, "shorthand for -json")
}

func main() {
	flag.Parse()

	if showVersion {
		fmt.Printf("kubecontext %s\n", version)
		return
	}

	// Load kubeconfig the same way kubectl does (honors $KUBECONFIG).
	rules := clientcmd.NewDefaultClientConfigLoadingRules()
	config, err := rules.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "error loading kubeconfig: %v\n", err)
		os.Exit(1)
	}
	if len(config.Contexts) == 0 {
		fmt.Fprintln(os.Stderr, "no contexts found in kubeconfig")
		os.Exit(1)
	}

	// Collect and sort context names for stable output.
	names := make([]string, 0, len(config.Contexts))
	for name := range config.Contexts {
		names = append(names, name)
	}
	sort.Strings(names)

	// Non-interactive modes.
	if showCurrent {
		fmt.Println(config.CurrentContext)
		return
	}

	if listOnly {
		for _, name := range names {
			marker := "  "
			if name == config.CurrentContext {
				marker = "->"
			}
			fmt.Printf("%s %s\n", marker, name)
		}
		return
	}

	if exportJSON {
		infos := make([]contextInfo, 0, len(names))
		for _, name := range names {
			info := contextInfo{Name: name, Current: name == config.CurrentContext}
			if ctx := config.Contexts[name]; ctx != nil {
				info.Cluster = ctx.Cluster
				info.User = ctx.AuthInfo
			}
			infos = append(infos, info)
		}
		out, err := json.MarshalIndent(infos, "", "  ")
		if err != nil {
			fmt.Fprintf(os.Stderr, "error encoding json: %v\n", err)
			os.Exit(1)
		}
		fmt.Println(string(out))
		return
	}

	// Build select options. huh.Options carry only Key and Value, so we
	// fold cluster/user info into the label text. Bonus: the built-in "/"
	// filter then also matches cluster and user names.
	choice := config.CurrentContext
	opts := make([]huh.Option[string], 0, len(names))
	for _, name := range names {
		label := name
		if ctx := config.Contexts[name]; ctx != nil {
			label = fmt.Sprintf("%s  (cluster: %s, user: %s)", name, ctx.Cluster, ctx.AuthInfo)
		}
		if name == config.CurrentContext {
			label += "  [current]"
		}
		opts = append(opts, huh.NewOption(label, name))
	}

	// Interactive picker; press "/" to type-filter the list.
	err = huh.NewForm(
		huh.NewGroup(
			huh.NewSelect[string]().
				Title("Select Kubernetes context").
				Filtering(true).
				Options(opts...).
				Value(&choice),
		),
	).Run()

	// Handle Ctrl+C / user abort gracefully.
	if err != nil {
		if errors.Is(err, huh.ErrUserAborted) {
			fmt.Println("aborted, nothing changed")
			return
		}
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	// Nothing to do if the selection matches the current context.
	if choice == config.CurrentContext {
		fmt.Printf("context unchanged: %s\n", choice)
		return
	}

	old := config.CurrentContext
	config.CurrentContext = choice
	// ModifyConfig writes the change back into the right kubeconfig file,
	// even for multi-file $KUBECONFIG setups — same mechanism kubectl uses.
	if err := clientcmd.ModifyConfig(rules, *config, true); err != nil {
		fmt.Fprintf(os.Stderr, "error writing kubeconfig: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("switched context: %s -> %s\n", old, choice)
}
