package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func fail(err error) {
	fmt.Fprintln(os.Stderr, "error:", err)
	os.Exit(1)
}

func main() {
	args := []string{}
	raw := os.Args[1:]
	for i := 0; i < len(raw); i++ {
		if raw[i] == "--lang" {
			if i+1 >= len(raw) || (raw[i+1] != "en" && raw[i+1] != "pt" && raw[i+1] != "es") {
				fmt.Fprintln(os.Stderr, "error: --lang must be en|pt|es")
				os.Exit(2)
			}
			i++
		} else {
			args = append(args, raw[i])
		}
	}
	cmd := "demo"
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "--version", "version":
		fmt.Println("ara1952 1.0.0")
	case "demo":
		out, _ := json.MarshalIndent(demo(), "", "  ")
		fmt.Println(string(out))
	case "menu":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara1952 menu <file.json>")
			os.Exit(2)
		}
		data, err := os.ReadFile(args[1])
		if err != nil {
			fail(err)
		}
		var in MenuInput
		if err := json.Unmarshal(data, &in); err != nil {
			fail(err)
		}
		res, err := planMenu(in)
		if err != nil {
			fail(err)
		}
		out, _ := json.MarshalIndent(res, "", "  ")
		fmt.Println(string(out))
	case "grafico":
		path := "assets/grafico.svg"
		if len(args) > 1 {
			path = args[1]
		}
		if err := os.WriteFile(path, []byte(graficoSVG()), 0o644); err != nil {
			fail(err)
		}
		fmt.Println(path)
	case "serve":
		if err := serve(); err != nil {
			fail(err)
		}
	default:
		fmt.Fprintln(os.Stderr, "usage: ara1952 demo|menu <file.json>|grafico [path]|serve|--version [--lang en|pt|es]")
		os.Exit(2)
	}
}
