package main

import (
	"fmt"
	"sync"
	"net/http"
	"golang.org/x/net/html"
)

func fetch(url <-chan string, title chan<- string, wg *sync.WaitGroup) {
	defer wg.Done()
	for u := range url {
	}
}

func main() {
	urls := []string{
		"https://golang.org",
		"https://go.dev",
		"https://pkg.go.dev",
		"https://tour.golang.org",
		"https://github.com",
		"https://gitlab.com",
		"https://bitbucket.org",
		"https://stackoverflow.com",
		"https://superuser.com",
		"https://serverfault.com",
		"https://stackexchange.com",
		"https://developer.mozilla.org",
		"https://w3schools.com",
		"https://geeksforgeeks.org",
		"https://freecodecamp.org",
		"https://tutorialspoint.com",
		"https://dev.to",
		"https://docs.python.org/3/",
		"https://kotlinlang.org",
		"https://rust-lang.org",
		"https://dart.dev",
		"https://example.com",
		"https://www.bbc.com",
		"https://www.cnn.com",
		"https://www.reuters.com",
		"https://www.nytimes.com",
		"https://www.theguardian.com",
		"https://www.forbes.com",
		"https://www.wired.com",
		"https://www.techcrunch.com",
		"https://www.medium.com",
		"https://www.google.com",
		"https://www.bing.com",
		"https://duckduckgo.com",
		"https://search.yahoo.com",
		"https://archive.org",
		"https://www.wikipedia.org",
		"https://www.wikidata.org",
		"https://www.quora.com",
		"https://www.reddit.com",
		"https://jsonplaceholder.typicode.com",
		"https://httpbin.org",
		"https://reqres.in",
		"https://pokeapi.co",
		"https://swapi.dev",
	}
	url := make(chan string, 20)
	title := make(chan string, 20)
	var wg sync.WaitGroup
}
