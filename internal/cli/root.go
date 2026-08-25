package cli

import (
	"fmt"
	"os"
)

func Run(args []string) int {
	if len(args) == 0 {
		return runServe([]string{})
	}
	switch args[0] {
	case "infil":
		return runInfil(args[1:])
	case "pond":
		return runPond(args[1:])
	case "example":
		return runExample(args[1:])
	case "series":
		return runSeries(args[1:])
	case "serve":
		return runServe(args[1:])
	case "help", "-h", "--help":
		printHelp()
		return 0
	case "version":
		fmt.Println("green-ampt 1.0.0")
		return 0
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n", args[0])
		printHelp()
		return 2
	}
}

func printHelp() {
	fmt.Println(`green-ampt: Green-Ampt ponded infiltration calculator

Usage:
  green-ampt                          start HTTP server on :8080
  green-ampt infil -ks 6.94e-6 -psi 0.11 -dtheta 0.25 -t 3600
  green-ampt pond -ks 6.94e-6 -psi 0.11 -dtheta 0.25 -i 2e-5
  green-ampt example -file example/loam.json
  green-ampt serve -addr :8080

HTTP:
  POST /api/infil      {"ks":6.94e-6,"psi":0.11,"dtheta":0.25,"t":3600}
  POST /api/pond-time  {"ks":6.94e-6,"psi":0.11,"dtheta":0.25,"i":2e-5}`)
}

func fail(err error) int {
	fmt.Fprintln(os.Stderr, "error:", err)
	return 1
}
