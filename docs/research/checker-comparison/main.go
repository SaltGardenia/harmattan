package main

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/gofhir/validator/v2/pkg/validator"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"sync"
	"time"
)

func main() {
	t := time.Now()
	v, err := validator.New(validator.WithVersion("4.0.1"), validator.WithPackageTgz("/in/pkg.tgz"))
	if err != nil {
		panic(err)
	}
	start := time.Since(t)
	files, _ := filepath.Glob("/in/cases/*.json")
	sort.Strings(files)
	type R struct {
		Name   string
		Valid  bool
		Errors []string
	}
	var out []R
	data := map[string][]byte{}
	for _, f := range files {
		b, _ := os.ReadFile(f)
		data[f] = b
		r, err := v.Validate(context.Background(), b)
		if err != nil {
			out = append(out, R{filepath.Base(f), false, []string{"ERR " + err.Error()}})
			continue
		}
		x := R{Name: filepath.Base(f), Valid: !r.HasErrors()}
		for _, i := range r.Issues {
			if string(i.Severity) == "error" || string(i.Severity) == "fatal" {
				x.Errors = append(x.Errors, i.Diagnostics)
			}
		}
		out = append(out, x)
	}
	var d []time.Duration
	for k := 0; k < 25; k++ {
		for _, f := range files {
			s := time.Now()
			v.Validate(context.Background(), data[f])
			d = append(d, time.Since(s))
		}
	}
	sort.Slice(d, func(i, j int) bool { return d[i] < d[j] })
	s := time.Now()
	var wg sync.WaitGroup
	ch := make(chan []byte)
	n := 2000
	for w := 0; w < 4; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for b := range ch {
				v.Validate(context.Background(), b)
			}
		}()
	}
	for i := 0; i < n; i++ {
		ch <- data[files[i%len(files)]]
	}
	close(ch)
	wg.Wait()
	batch := time.Since(s)
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	fmt.Fprintf(os.Stderr, "start %v | warm p50 %v p95 %v max %v n=%d | %d records, 4 workers %v | Go memory from OS %d MB\n", start.Round(time.Millisecond), d[len(d)/2], d[len(d)*95/100], d[len(d)-1], len(d), n, batch.Round(time.Millisecond), m.Sys>>20)
	b, _ := json.MarshalIndent(out, "", " ")
	os.WriteFile("/out/r.json", b, 0644)
}
