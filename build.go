// Description
//
// This program aims to make building Go programs for end users easier by just
// calling it with `go run`, without having to setup a GOPATH.
//
// This program checks for a minimum Go version. It will use Go modules for
// compilation. It builds the package configured as Main in the Config struct.
// It is adapted from the restic build.go, see
// https://github.com/restic/restic/blob/master/build.go

// BSD 2-Clause License
//
// Copyright (c) 2016-2018, Alexander Neumann <alexander@bumpern.de>
// All rights reserved.
//
// This file has been derived from the repository at:
// https://github.com/fd0/build-go
//
// Redistribution and use in source and binary forms, with or without
// modification, are permitted provided that the following conditions are met:
//
// * Redistributions of source code must retain the above copyright notice, this
//   list of conditions and the following disclaimer.
//
// * Redistributions in binary form must reproduce the above copyright notice,
//   this list of conditions and the following disclaimer in the documentation
//   and/or other materials provided with the distribution.
//
// THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS "AS IS"
// AND ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT LIMITED TO, THE
// IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR A PARTICULAR PURPOSE ARE
// DISCLAIMED. IN NO EVENT SHALL THE COPYRIGHT HOLDER OR CONTRIBUTORS BE LIABLE
// FOR ANY DIRECT, INDIRECT, INCIDENTAL, SPECIAL, EXEMPLARY, OR CONSEQUENTIAL
// DAMAGES (INCLUDING, BUT NOT LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR
// SERVICES; LOSS OF USE, DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER
// CAUSED AND ON ANY THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY,
// OR TORT (INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE
// OF THIS SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.

//go:build ignore_build_go

package main

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
)

// config contains the configuration for the program to build.
var config = Config{
	Name:             "md2html",                   // name of the program executable
	Namespace:        "github.com/twotwo/md2html", // module path
	Main:             "./cmd/md2html",             // package name for the main package
	DefaultBuildTags: nil,                         // build tags which are always used
	Tests:            []string{"./..."},           // tests to run with -T
	MinVersion:       GoVersion{Major: 1, Minor: 24},
}

// Config configures the build.
type Config struct {
	Name             string
	Namespace        string
	Main             string
	DefaultBuildTags []string
	Tests            []string
	MinVersion       GoVersion
}

var (
	verbose   bool
	runTests  bool
	enableCGO bool
	enablePIE bool
	goVersion = ParseGoVersion(runtime.Version())
)

// die prints the message to stderr and exits with an error code.
func die(message string, args ...interface{}) {
	fmt.Fprintf(os.Stderr, message, args...)
	os.Exit(1)
}

func showUsage(output io.Writer) {
	fmt.Fprintf(output, "USAGE: go run build.go OPTIONS\n")
	fmt.Fprintf(output, "\n")
	fmt.Fprintf(output, "OPTIONS:\n")
	fmt.Fprintf(output, "  -v      --verbose       output more messages\n")
	fmt.Fprintf(output, "  -t      --tags          specify additional build tags\n")
	fmt.Fprintf(output, "  -T      --test          run tests after building\n")
	fmt.Fprintf(output, "  -o      --output        set output file name\n")
	fmt.Fprintf(output, "          --enable-cgo    use CGO to link against libc\n")
	fmt.Fprintf(output, "          --enable-pie    use PIE buildmode\n")
	fmt.Fprintf(output, "          --goos value    set GOOS for cross-compilation\n")
	fmt.Fprintf(output, "          --goarch value  set GOARCH for cross-compilation\n")
	fmt.Fprintf(output, "          --goarm value   set GOARM for cross-compilation\n")
	fmt.Fprintf(output, "          --version       print the version and exit\n")
	fmt.Fprintf(output, "  -h      --help          show this help\n")
}

func verbosePrintf(message string, args ...interface{}) {
	if !verbose {
		return
	}
	fmt.Printf("build: "+message, args...)
}

// printEnv prints Go-relevant environment variables in a nice way using verbosePrintf.
func printEnv(env []string) {
	verbosePrintf("environment (GO*):\n")
	for _, v := range env {
		if !strings.HasPrefix(v, "GO") {
			continue
		}
		verbosePrintf("  %s\n", v)
	}
}

// build runs "go build args..." with the given environment.
func build(cwd string, env map[string]string, args ...string) error {
	// -trimpath removes all absolute paths from the binary.
	a := []string{"build", "-trimpath"}
	if enablePIE {
		a = append(a, "-buildmode=pie")
	}
	a = append(a, args...)

	cmd := exec.Command("go", a...)
	cmd.Env = os.Environ()
	for k, v := range env {
		cmd.Env = append(cmd.Env, k+"="+v)
	}
	if !enableCGO {
		cmd.Env = append(cmd.Env, "CGO_ENABLED=0")
	}
	printEnv(cmd.Env)

	cmd.Dir = cwd
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	verbosePrintf("chdir %q\n", cwd)
	verbosePrintf("go %q\n", a)
	return cmd.Run()
}

// test runs "go test args..." with the given environment.
func test(cwd string, env map[string]string, args ...string) error {
	args = append([]string{"test", "-count", "1"}, args...)
	cmd := exec.Command("go", args...)
	cmd.Env = os.Environ()
	for k, v := range env {
		cmd.Env = append(cmd.Env, k+"="+v)
	}
	if !enableCGO {
		cmd.Env = append(cmd.Env, "CGO_ENABLED=0")
	}
	cmd.Dir = cwd
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	printEnv(cmd.Env)
	verbosePrintf("chdir %q\n", cwd)
	verbosePrintf("go %q\n", args)
	return cmd.Run()
}

// getVersionFromFile reads the version from the file VERSION in the current directory.
func getVersionFromFile() string {
	buf, err := os.ReadFile("VERSION")
	if err != nil {
		verbosePrintf("error reading file VERSION: %v\n", err)
		return ""
	}
	return strings.TrimSpace(string(buf))
}

// getVersion combines the VERSION file and the git describe output.
func getVersion() string {
	versionFile := getVersionFromFile()
	versionGit := getVersionFromGit()
	verbosePrintf("version from file 'VERSION' is %q, version from git %q\n", versionFile, versionGit)

	switch {
	case versionFile == "":
		return versionGit
	case versionGit == "":
		return versionFile
	}
	return fmt.Sprintf("%s (%s)", versionFile, versionGit)
}

// getVersionFromGit returns a version string identifying the current commit.
func getVersionFromGit() string {
	cmd := exec.Command("git", "describe", "--long", "--tags", "--dirty", "--always")
	out, err := cmd.Output()
	if err != nil {
		verbosePrintf("git describe returned error: %v\n", err)
		return ""
	}
	version := strings.TrimSpace(string(out))
	verbosePrintf("git version is %s\n", version)
	return version
}

// Constants represents constants set in the final binary via compiler flags.
type Constants map[string]string

// LDFlags returns the string that can be passed to go build's -ldflags.
func (cs Constants) LDFlags() string {
	l := make([]string, 0, len(cs))
	for k, v := range cs {
		l = append(l, fmt.Sprintf(`-X "%s=%s"`, k, v))
	}
	return strings.Join(l, " ")
}

// GoVersion is the version of Go used to compile the project.
type GoVersion struct {
	Major int
	Minor int
	Patch int
}

// ParseGoVersion parses the Go version s. If s cannot be parsed, the returned GoVersion is null.
func ParseGoVersion(s string) (v GoVersion) {
	if !strings.HasPrefix(s, "go") {
		return
	}

	s = s[2:]
	data := strings.Split(s, ".")
	if len(data) < 2 || len(data) > 3 {
		return GoVersion{}
	}
	var err error
	v.Major, err = strconv.Atoi(data[0])
	if err != nil {
		return GoVersion{}
	}
	for s := data[1]; s != ""; s = s[:len(s)-1] {
		v.Minor, err = strconv.Atoi(s)
		if err == nil {
			break
		}
	}
	if v.Minor == 0 {
		return GoVersion{}
	}
	if len(data) >= 3 {
		v.Patch, err = strconv.Atoi(data[2])
		if err != nil {
			return GoVersion{}
		}
	}
	return
}

// AtLeast returns true if v is at least as new as other. An empty version satisfies all versions.
func (v GoVersion) AtLeast(other GoVersion) bool {
	var empty GoVersion
	if v == empty {
		return true
	}
	if v.Major > other.Major {
		return true
	}
	if v.Major < other.Major {
		return false
	}
	if v.Minor > other.Minor {
		return true
	}
	if v.Minor < other.Minor {
		return false
	}
	return v.Patch >= other.Patch
}

func (v GoVersion) String() string {
	return fmt.Sprintf("Go %d.%d.%d", v.Major, v.Minor, v.Patch)
}

// optionValue returns the value following params[i], checking bounds.
func optionValue(params []string, i int, name string) string {
	if i+1 >= len(params) {
		die("%s given but no value specified\n", name)
	}
	return params[i+1]
}

func main() {
	if !goVersion.AtLeast(config.MinVersion) {
		fmt.Fprintf(os.Stderr, "Detected version %s is too old, md2html requires at least %s\n", goVersion, config.MinVersion)
		os.Exit(1)
	}

	buildTags := append([]string{}, config.DefaultBuildTags...)
	params := os.Args[1:]
	env := map[string]string{
		"GO111MODULE": "on",
		"GOOS":        runtime.GOOS,
		"GOARCH":      runtime.GOARCH,
		"GOARM":       "",
	}
	var outputFilename string

	for i := 0; i < len(params); i++ {
		arg := params[i]
		switch arg {
		case "-v", "--verbose":
			verbose = true
		case "-t", "-tags", "--tags":
			buildTags = append(buildTags, strings.Split(optionValue(params, i, arg), " ")...)
			i++
		case "-o", "--output":
			outputFilename = optionValue(params, i, arg)
			i++
		case "-T", "--test":
			runTests = true
		case "--enable-cgo":
			enableCGO = true
		case "--enable-pie":
			enablePIE = true
		case "--goos":
			env["GOOS"] = optionValue(params, i, arg)
			i++
		case "--goarch":
			env["GOARCH"] = optionValue(params, i, arg)
			i++
		case "--goarm":
			env["GOARM"] = optionValue(params, i, arg)
			i++
		case "--version":
			fmt.Println(getVersion())
			return
		case "-h", "--help":
			showUsage(os.Stdout)
			return
		default:
			fmt.Fprintf(os.Stderr, "Error: unknown option %q\n\n", arg)
			showUsage(os.Stderr)
			os.Exit(1)
		}
	}

	verbosePrintf("detected Go version %v\n", goVersion)
	preserveSymbols := false
	for i := range buildTags {
		buildTags[i] = strings.TrimSpace(buildTags[i])
		if buildTags[i] == "debug" || buildTags[i] == "profile" {
			preserveSymbols = true
		}
	}
	verbosePrintf("build tags: %s\n", buildTags)

	root, err := os.Getwd()
	if err != nil {
		die("Getwd(): %v\n", err)
	}
	if outputFilename == "" {
		outputFilename = config.Name
		if env["GOOS"] == "windows" {
			outputFilename += ".exe"
		}
	}
	output := outputFilename
	if !filepath.IsAbs(output) {
		output = filepath.Join(root, output)
	}

	version := getVersion()
	constants := Constants{}
	if version != "" {
		constants["main.version"] = version
	}
	ldflags := constants.LDFlags()
	if !preserveSymbols {
		ldflags = "-s -w " + ldflags
	}
	verbosePrintf("ldflags: %s\n", ldflags)

	mainPackage := config.Main
	if strings.HasPrefix(mainPackage, config.Namespace) {
		mainPackage = strings.Replace(mainPackage, config.Namespace, "./", 1)
	}
	buildTarget := filepath.FromSlash(mainPackage)
	buildCWD, err := os.Getwd()
	if err != nil {
		die("unable to determine current working directory: %v\n", err)
	}

	buildArgs := []string{
		"-tags", strings.Join(buildTags, " "),
		"-ldflags", ldflags,
		"-o", output, buildTarget,
	}
	if err := build(buildCWD, env, buildArgs...); err != nil {
		die("build failed: %v\n", err)
	}

	if runTests {
		verbosePrintf("running tests\n")
		if err := test(buildCWD, env, config.Tests...); err != nil {
			die("running tests failed: %v\n", err)
		}
	}
}
