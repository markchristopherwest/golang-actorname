/*
actorname: CLI for generating human-readable, random names
for objects (e.g. hostnames, containers, blobs)

Copyright 2014 Mark Christopher West <markchristopherwest@gmail.com>

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

	http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

// Command actorname prints a random, human-readable actor name.
//
// usage: actorname [-w|--words INT] [-l|--letters INT] [-s|--separator STR] [-v|--verbose]
package main

import (
	"flag"
	"fmt"
	"log/slog"
	"os"

	actorname "github.com/markchristopherwest/golang-actorname"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		slog.Error("actorname failed", "err", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	fs := flag.NewFlagSet("actorname", flag.ContinueOnError)

	var (
		words     int
		letters   int
		separator string
		verbose   bool
	)
	// Register each option under both its short and long name, matching the
	// manpage (-w|--words, -l|--letters, -s|--separator).
	fs.IntVar(&words, "w", actorname.DefaultWords, "number of words in the name")
	fs.IntVar(&words, "words", actorname.DefaultWords, "number of words in the name")
	fs.IntVar(&letters, "l", 0, "maximum number of letters in each word (0 = unlimited)")
	fs.IntVar(&letters, "letters", 0, "maximum number of letters in each word (0 = unlimited)")
	fs.StringVar(&separator, "s", actorname.DefaultSeparator, "string used to separate name words")
	fs.StringVar(&separator, "separator", actorname.DefaultSeparator, "string used to separate name words")
	fs.BoolVar(&verbose, "v", false, "enable debug logging to stderr")
	fs.BoolVar(&verbose, "verbose", false, "enable debug logging to stderr")

	if err := fs.Parse(args); err != nil {
		// flag already printed usage to stderr; signal a usage error.
		os.Exit(2)
	}

	// Logs go to stderr so the generated name on stdout stays pipeable
	// (e.g. `docker run --name "$(actorname)"`).
	level := slog.LevelWarn
	if verbose {
		level = slog.LevelDebug
	}
	logger := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: level}))
	slog.SetDefault(logger)
	actorname.SetLogger(logger)

	name, err := actorname.GenerateWithOptions(actorname.Options{
		Words:     words,
		Separator: separator,
		Letters:   letters,
	})
	if err != nil {
		return err
	}

	fmt.Println(name)
	return nil
}
