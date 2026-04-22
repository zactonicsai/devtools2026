package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
)

func main() {
	// 1. Define command-line flags
	port := flag.String("port", "6977", "Port to serve on")
	dir := flag.String("dir", ".", "Directory to serve")

	// 2. Customize the Usage message
	flag.Usage = func() {
		// os.Args[0] is the name of the compiled binary/command
		fmt.Fprintf(os.Stderr, "Usage of %s:\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "\nThis tool starts a local HTTP server to serve static files from a specified directory.\n\n")

		fmt.Fprintf(os.Stderr, "Options:\n")
		// This prints the standard flag descriptions we defined above
		flag.PrintDefaults()

		fmt.Fprintf(os.Stderr, "\nExamples:\n")
		fmt.Fprintf(os.Stderr, "  Serve current directory on default port (6977):\n")
		fmt.Fprintf(os.Stderr, "    %s\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  Serve a specific directory on port 3000:\n")
		fmt.Fprintf(os.Stderr, "    %s -port 3000 -dir ./public\n", os.Args[0])
	}

	// 3. Parse the flags from the command line
	flag.Parse()

	// 4. Serve static files from the specified directory
	fs := http.FileServer(http.Dir(*dir))
	http.Handle("/", fs)

	// 5. Format the address string
	addr := fmt.Sprintf(":%s", *port)

	fmt.Printf("Server started at http://localhost%s\n", addr)
	fmt.Printf("Serving directory: %s\n", *dir)

	// 6. Start the server
	log.Fatal(http.ListenAndServe(addr, nil))
}
