// kubecontext is a small interactive Kubernetes context switcher.
// It loads all contexts from the kubeconfig, lets the user pick one
// via a Charm huh form, and persists the change like kubectl does.
//
// Usage:
//
//	kubecontext            # interactive switcher (with health check)
//	kubecontext -list      # print all contexts (current one marked)
//	kubecontext -current   # print the current context only
//	kubecontext -json      # print all contexts as JSON
package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"net"
	"os"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/mrtoadie/go-kubecontext-switcher/internal/theme"

	"github.com/charmbracelet/huh"
	"k8s.io/client-go/tools/clientcmd"
	clientcmdapi "k8s.io/client-go/tools/clientcmd/api"
)

// ANSI color codes for our own stdout/stderr output, matching the
// soft look used across the mrtoadie Go tool family (see
// go-velero-manager, go-clustercheck). Explicitly typed as string:
// untyped constants break concatenation with other string expressions.
const (
	colReset string = "\033[0m"
	colBold  string = "\033[1m"
	colRed   string = "\033[38;5;203m" // soft red (errors)
	colGreen string = "\033[38;5;114m" // soft green (success)
	colBlue  string = "\033[38;5;110m" // soft blue (headers/info)
	colDim   string = "\033[2m"
)

var (
	version = "dev" // overridden via -ldflags "-X main.version=..."

	listOnly    bool
	showCurrent bool
	showVersion bool
	exportJSON  bool

	checkTimeout time.Duration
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

	flag.DurationVar(&checkTimeout, "timeout", 800*time.Millisecond,
		"health check timeout per context (interactive mode only)")
}

// clusterServer resolves the API server URL for a context name.
// Returns "" if the context or its cluster is unknown.
func clusterServer(ctxs map[string]*clientcmdapi.Context,
	clusters map[string]*clientcmdapi.Cluster, name string) string {
	ctx, ok := ctxs[name]
	if !ok || ctx == nil {
		return ""
	}
	cluster, ok := clusters[ctx.Cluster]
	if !ok || cluster == nil {
		return ""
	}
	return cluster.Server
}

// dialOK performs a bare TCP dial against host:port from a server URL.
// Defaults: https -> 443, http -> 80. Paths are ignored.
func dialOK(server string, timeout time.Duration) bool {
	server = strings.TrimSpace(server)
	if server == "" {
		return false
	}
	host := server
	switch {
	case strings.HasPrefix(server, "https://"):
		host = strings.TrimPrefix(server, "https://")
	case strings.HasPrefix(server, "http://"):
		host = strings.TrimPrefix(server, "http://")
	default:
		return false // no scheme, no guesswork
	}
	// Cut path and query; apply default port if none given.
	if i := strings.IndexAny(host, "/?#"); i != -1 {
		host = host[:i]
	}
	if !strings.Contains(host, ":") {
		port := "443"
		if strings.HasPrefix(server, "http://") {
			port = "80"
		}
		host = net.JoinHostPort(host, port)
	}
	conn, err := net.DialTimeout("tcp", host, timeout)
	if err != nil {
		return false
	}
	conn.Close()
	return true
}

// checkContexts dials every context's API server in parallel.
// Worst case costs one timeout in total, not one per context.
func checkContexts(ctxs map[string]*clientcmdapi.Context,
	clusters map[string]*clientcmdapi.Cluster, names []string,
	timeout time.Duration) map[string]bool {
	results := make(map[string]bool, len(names))
	var mu sync.Mutex
	var wg sync.WaitGroup
	for _, name := range names {
		server := clusterServer(ctxs, clusters, name) // "" if unknown
		wg.Add(1)
		go func(name, server string) {
			defer wg.Done()
			ok := server != "" && dialOK(server, timeout)
			mu.Lock()
			results[name] = ok
			mu.Unlock()
		}(name, server)
	}
	wg.Wait()
	return results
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
		fmt.Fprintf(os.Stderr, "%serror:%s %v\n", colRed, colReset, err)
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

	// Non-interactive modes stay instant: no health check here.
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
			fmt.Fprintf(os.Stderr, "%serror:%s %v\n", colRed, colReset, err)
			os.Exit(1)
		}
		fmt.Println(string(out))
		return
	}

	// Parallel health check: ● reachable, ○ known but dead, ? no server URL.
	// Per-option colors: huh's theme styles all options uniformly, but
	// lipgloss passes embedded ANSI codes through, so the status glyph
	// can carry its own clustercheck-family color inside the label.
	health := checkContexts(config.Contexts, config.Clusters, names, checkTimeout)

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
		status := colBlue + "? " + colReset // no resolvable server URL
		switch {
		case health[name]:
			status = colGreen + "● " + colReset
		case clusterServer(config.Contexts, config.Clusters, name) != "":
			status = colRed + "○ " + colReset // server known, but unreachable
		}
		label = status + label
		opts = append(opts, huh.NewOption(label, name))
	}

	// Interactive picker; press "/" to type-filter the list.
	// The custom theme carries the family look (same as kvm-configurator);
	// per-option status colors ride along as ANSI codes inside the labels.

	//fmt.Printf("%s%s| kubecontext-switcher%s\n", colBold, colBlue, colReset)
	fmt.Printf("%s%s| kubecontext-switcher %s%s\n", colBold, colBlue, version, colReset)
	//fmt.Printf("%sChecking cluster reachability...%s\n", colDim, colReset)

	err = huh.NewForm(
		huh.NewGroup(
			huh.NewSelect[string]().
				Title("Select Kubernetes context").Description("type to search").
				Filtering(true).
				Options(opts...).
				Value(&choice),
		),
	).WithTheme(theme.MyTheme()).Run()

	// Handle Ctrl+C / user abort gracefully.
	if err != nil {
		if errors.Is(err, huh.ErrUserAborted) {
			fmt.Printf("%saborted%s, nothing changed\n", colBlue, colReset)
			return
		}
		fmt.Fprintf(os.Stderr, "%serror:%s %v\n", colRed, colReset, err)
		os.Exit(1)
	}

	// Nothing to do if the selection matches the current context.
	if choice == config.CurrentContext {
		fmt.Printf("%scontext unchanged:%s %s\n", colBlue, colReset, choice)
		return
	}

	old := config.CurrentContext
	config.CurrentContext = choice
	// ModifyConfig writes the change back into the right kubeconfig file,
	// even for multi-file $KUBECONFIG setups — same mechanism kubectl uses.
	if err := clientcmd.ModifyConfig(rules, *config, true); err != nil {
		fmt.Fprintf(os.Stderr, "%serror:%s %v\n", colRed, colReset, err)
		os.Exit(1)
	}

	fmt.Printf("%sswitched context:%s %s -> %s\n", colGreen, colReset, old, choice)
}
