package main

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"unicode"
)

var stopWords = map[string]bool{
	"the": true, "a": true, "an": true, "and": true, "or": true,
	"of": true, "in": true, "to": true, "for": true, "with": true, "is": true,
}

func stem(w string) string {
	for _, suf := range []string{"ational", "ization", "ingly", "edly", "ment", "ness", "ing", "ies", "ed", "es", "s"} {
		if len(w) > len(suf)+2 && strings.HasSuffix(w, suf) {
			if suf == "ies" {
				return w[:len(w)-3] + "y"
			}
			return w[:len(w)-len(suf)]
		}
	}
	return w
}

func tokenize(text string) []string {
	var tokens []string
	var cur strings.Builder
	flush := func() {
		if cur.Len() == 0 {
			return
		}
		w := strings.ToLower(cur.String())
		cur.Reset()
		if !stopWords[w] {
			tokens = append(tokens, stem(w))
		}
	}
	for _, r := range text {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			cur.WriteRune(r)
		} else {
			flush()
		}
	}
	flush()
	return tokens
}

type posting struct {
	docID int
	tf    int
}

type searchHit struct {
	docID int
	score float64
}

type invertedIndex struct {
	postings map[string][]posting
	docLens  map[int]int
	totalLen int
	k1       float64
	b        float64
}

func newInvertedIndex() *invertedIndex {
	return &invertedIndex{
		postings: make(map[string][]posting),
		docLens:  make(map[int]int),
		k1:       1.5,
		b:        0.75,
	}
}

func (idx *invertedIndex) AddDoc(docID int, text string) {
	toks := tokenize(text)
	idx.docLens[docID] = len(toks)
	idx.totalLen += len(toks)
	tf := make(map[string]int)
	for _, t := range toks {
		tf[t]++
	}
	for term, freq := range tf {
		idx.postings[term] = append(idx.postings[term], posting{docID: docID, tf: freq})
	}
}

func (idx *invertedIndex) Search(query string) []searchHit {
	qTerms := tokenize(query)
	N := float64(len(idx.docLens))
	if N == 0 || len(qTerms) == 0 {
		return nil
	}
	avgDL := float64(idx.totalLen) / N
	scores := make(map[int]float64)

	seenQ := make(map[string]bool)
	for _, term := range qTerms {
		if seenQ[term] {
			continue
		}
		seenQ[term] = true
		ps := idx.postings[term]
		df := float64(len(ps))
		if df == 0 {
			continue
		}
		idf := math.Log((N-df+0.5)/(df+0.5) + 1.0)
		for _, p := range ps {
			dl := float64(idx.docLens[p.docID])
			tf := float64(p.tf)
			num := tf * (idx.k1 + 1.0)
			den := tf + idx.k1*(1.0-idx.b+idx.b*(dl/avgDL))
			scores[p.docID] += idf * (num / den)
		}
	}

	hits := make([]searchHit, 0, len(scores))
	for id, sc := range scores {
		hits = append(hits, searchHit{docID: id, score: sc})
	}
	sort.Slice(hits, func(i, j int) bool {
		if math.Abs(hits[i].score-hits[j].score) > 1e-12 {
			return hits[i].score > hits[j].score
		}
		return hits[i].docID < hits[j].docID
	})
	return hits
}

func main() {
	idx := newInvertedIndex()
	docs := map[int]string{
		1: "Distributed consensus algorithms like Raft guarantee linearizability and replication",
		2: "Storage engines using LSM trees optimize write throughput via compaction and sorted tables",
		3: "Raft leader election handles network partitions and log replication across nodes",
		4: "Full-text searching indexes tokenize documents and rank queries using BM25 scoring",
		5: "B-Tree storage engines provide fast point lookups and ordered range scanning",
	}
	for id, text := range docs {
		idx.AddDoc(id, text)
	}

	// Query matching stemmed forms ("replications", "raft", "leaders").
	hits := idx.Search("Raft leaders replication")
	if len(hits) < 2 {
		panic("expected at least 2 hits for Raft query")
	}
	if hits[0].docID != 3 {
		panic(fmt.Sprintf("expected doc 3 ranked first, got %d", hits[0].docID))
	}
	if hits[1].docID != 1 {
		panic(fmt.Sprintf("expected doc 1 ranked second, got %d", hits[1].docID))
	}

	// Stemming check: "indexing" -> "index", "ranked" -> "rank".
	hits2 := idx.Search("indexing ranked BM25")
	if len(hits2) != 1 || hits2[0].docID != 4 {
		panic(fmt.Sprintf("unexpected BM25 query hits: %+v", hits2))
	}

	// Storage engine query should return both docs 2 and 5.
	hits3 := idx.Search("storage engine")
	if len(hits3) != 2 {
		panic(fmt.Sprintf("expected 2 storage hits, got %d", len(hits3)))
	}

	fmt.Println("OK: projects/p033_fulltext_index")
}
