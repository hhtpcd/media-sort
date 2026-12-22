package mediasearch

import (
	"fmt"
	"log"
	"sync"

	"github.com/fatih/color"
)

const debugMode = false

// search function interface
type search func(string, string, MediaType) ([]Result, error)

// various searches based on media-type
var tvSearches = []search{searchTVMaze, searchMovieDB, searchDuckDuckGo}
var movieSearches = []search{searchMovieDB, searchDuckDuckGo}

// thread-safe global search cache
// lock protects the cache/inflight maps
var lock sync.Mutex
var cache = map[searchKey]Result{} //TODO(jpillora) global cache will grow forever, should convert to LRU cache
var inflight = map[searchKey]*searchCall{}

type searchKey struct {
	query, year string
	mediaType   MediaType
	threshold   int
}

type searchCall struct {
	done   chan struct{}
	result Result
	err    error
}

// Search for IMDB data (query is required, year and media type are optional)
func Search(query, year, mediatype string) (Result, error) {
	return SearchThreshold(query, year, mediatype, DefaultThreshold)
}

// SearchThreshold for IMDB data with a specific match threshoold
func SearchThreshold(query, year, mediatype string, threshold int) (Result, error) {
	if year != "" && !onlyYear.MatchString(year) {
		return Result{}, fmt.Errorf("Invalid year (%s)", year)
	}
	mt := MediaType(mediatype)
	if mediatype != "" && mt != Movie && mt != Series {
		return Result{}, fmt.Errorf("Invalid media type (%s)", mediatype)
	}
	key := searchKey{query: query, year: year, mediaType: mt, threshold: threshold}
	lock.Lock()
	if result, ok := cache[key]; ok {
		lock.Unlock()
		return result, nil
	}
	if call, ok := inflight[key]; ok {
		lock.Unlock()
		<-call.done
		return call.result, call.err
	}
	call := &searchCall{done: make(chan struct{})}
	inflight[key] = call
	lock.Unlock()

	call.result, call.err = searchProviders(query, year, mt, threshold)
	lock.Lock()
	if call.err == nil {
		cache[key] = call.result
	}
	delete(inflight, key)
	close(call.done)
	lock.Unlock()
	return call.result, call.err
}

func searchProviders(query, year string, mt MediaType, threshold int) (Result, error) {
	//show searches
	msg := fmt.Sprintf("Searching %s", color.CyanString(query))
	if m := string(mt); m != "" {
		msg += " (" + color.CyanString(m) + ")"
	}
	if year != "" {
		msg += " from " + color.CyanString(year)
	}
	log.Print(msg)
	//search various search engines
	searchEngines := movieSearches
	if mt == Series {
		searchEngines = tvSearches
	}
	//search returns results
	var results []Result
	var err error
	for _, s := range searchEngines {
		results, err = s(query, year, mt)
		if len(results) > 0 {
			break
		}
	}
	if len(results) == 0 && err != nil {
		return Result{}, fmt.Errorf("No results (%s)", err)
	}
	if len(results) == 0 {
		return Result{}, fmt.Errorf("No results")
	}
	//matcher picks result (r)
	m := matcher{query: query, year: year, threshold: threshold}
	otherTypes := []Result{}
	for _, result := range results {
		//only consider tv/movies
		if string(result.Type) != "" && result.Type != Series && result.Type != Movie {
			continue
		}
		//if media type set, ensure match
		if mt != "" && result.Type != mt {
			otherTypes = append(otherTypes, result)
		} else {
			m.add(result)
		}
	}
	if len(m.resultSlice) == 0 {
		//if nothing was added, use mismatched types
		for _, result := range otherTypes {
			m.add(result)
		}
	}
	return m.bestMatch()
}
