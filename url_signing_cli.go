package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {
	r := flag.String("r", "", "CDN domain")
	p := flag.String("p", "", "file path")
	k := flag.String("k", "", "URL Signing Key")
	s := flag.String("s", "https", "scheme (http or https)")
	e := flag.String("e", "", "expiration time, UNIX timestamp")
	i := flag.String("i", "", "IP (allow access only from this IP)")
	t := flag.String("t", "URL", "output type: URL, PATH, HLS_URL, HLS_PATH")
	flag.Parse()

	out, err := GenerateSignedUrl(*s, *r, *p, *k, *e, *i, *t)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println(out)
}
