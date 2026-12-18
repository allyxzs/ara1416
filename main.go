package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

const version = "1.0.0"

func printJSON(v any) {
	data, _ := json.MarshalIndent(v, "", "  ")
	fmt.Println(string(data))
}

func main() {
	var args []string
	for _, x := range os.Args[1:] {
		if !strings.HasPrefix(x, "--lang") {
			args = append(args, x)
		}
	}
	if len(args) == 0 {
		fmt.Println("usage: ara1416 demo | monitor <file.json> | grafico <out.svg> | serve | --version")
		return
	}
	switch args[0] {
	case "--version":
		fmt.Println("ara1416 " + version)
	case "demo":
		out, err := Monitor(MonitorInput{Readings: DemoReadings})
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		printJSON(out)
	case "monitor":
		data, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		var in MonitorInput
		if err := json.Unmarshal(data, &in); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		out, err := Monitor(in)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		printJSON(out)
	case "grafico":
		out := "assets/grafico.svg"
		if len(args) > 1 {
			out = args[1]
		}
		if err := os.WriteFile(out, []byte(GraficoSVG()), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println(out)
	case "serve":
		if err := serve(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		fmt.Fprintln(os.Stderr, "unknown command:", args[0])
		os.Exit(2)
	}
}
