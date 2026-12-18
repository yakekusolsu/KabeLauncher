package main

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/liteldev/LeviLauncher/internal/fabricbridge"
)

func main() {
	if len(os.Args) < 3 {
		fmt.Fprintln(os.Stderr, "usage: kabe-fabric-bridge analyze <jar> | generate <jar> <output-dir> | package <output-dir>")
		os.Exit(2)
	}
	var err error
	switch os.Args[1] {
	case "analyze":
		var r fabricbridge.Report
		r, err = fabricbridge.Analyze(os.Args[2])
		if err == nil {
			err = json.NewEncoder(os.Stdout).Encode(r)
		}
	case "generate":
		if len(os.Args) != 4 {
			err = fmt.Errorf("generate needs JAR and output directory")
			break
		}
		var p fabricbridge.Plan
		p, err = fabricbridge.Prepare(os.Args[2])
		if err == nil {
			err = fabricbridge.Generate(p, os.Args[3])
		}
		if err == nil {
			fmt.Println(p.Preview)
		}
	case "package":
		var result string
		result, err = fabricbridge.Package(os.Args[2])
		if err == nil {
			fmt.Println(result)
		}
	default:
		err = fmt.Errorf("unknown command: %s", os.Args[1])
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
