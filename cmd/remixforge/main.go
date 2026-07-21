package main

import "github.com/zuhairamahdi/remixforge/internal/cli"

func main() {
	if err := cli.Execute(); err != nil {
		panic(err)
	}
}
