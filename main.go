// Connect tree.go into web server + CLI benchmark runner.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Limit timeout request/response
const (
	maxN     = 200000
	maxSizes = 40
	maxReps  = 200
	maxWork  = 300_000_000 // total (jumlah n x reps) per permintaan
)

var (
	students []Student
	mu       sync.Mutex // only one benchmark at a time (to avoid OOM)
)

// JSON API respsonse structs
type benchResponse struct {
	Order     string   `json:"order"`
	Shape     string   `json:"shape"`
	Method    string   `json:"method"`
	Reps      int      `json:"reps"`
	Results   []Result `json:"results"`
	IterFit   Fit      `json:"iterFit"`
	RecFit    Fit      `json:"recFit"`
	SameOrder bool     `json:"sameOrder"`
	Preview   []string `json:"preview"`
}

// Write JSON response with proper headers
func writeJSON(w http.ResponseWriter, code int, v interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

// Write JSON error response with proper headers
func writeErr(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, map[string]string{"error": msg})
}

// Insertion Sort
func insertionSort(a []int) {
	for i := 1; i < len(a); i++ {
		key := a[i]
		j := i - 1
		for j >= 0 && a[j] > key {
			a[j+1] = a[j]
			j--
		}
		a[j+1] = key
	}
}

// Parse comma-separated sizes into sorted unique slice of ints, with validation.
func parseSizes(s string) ([]int, error) {
	var ns []int
	for _, p := range strings.Split(s, ",") {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		n, err := strconv.Atoi(p)
		if err != nil || n < 1 || n > maxN {
			return nil, fmt.Errorf("ukuran input harus bilangan bulat 1 sampai %d (ditemukan %q)", maxN, p)
		}
		ns = append(ns, n)
	}
	if len(ns) == 0 {
		return nil, fmt.Errorf("isi minimal satu ukuran input")
	}
	insertionSort(ns)
	uniq := ns[:1]
	for _, n := range ns[1:] {
		if n != uniq[len(uniq)-1] {
			uniq = append(uniq, n)
		}
	}
	if len(uniq) > maxSizes {
		return nil, fmt.Errorf("maksimal %d ukuran input", maxSizes)
	}
	return uniq, nil
}

// Handle /api/benchmark request
func handleBenchmark(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	order, shape, method := q.Get("order"), q.Get("shape"), q.Get("method")
	if _, ok := Algos[order]; !ok {
		writeErr(w, 400, "order harus pre, in, atau post")
		return
	}
	if shape != "h" && shape != "k" {
		writeErr(w, 400, "shape harus h atau k")
		return
	}
	if method != "iter" && method != "rec" && method != "both" {
		writeErr(w, 400, "method harus iter, rec, atau both")
		return
	}
	ns, err := parseSizes(q.Get("sizes"))
	if err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	reps, err := strconv.Atoi(q.Get("reps"))
	if err != nil || reps < 1 || reps > maxReps {
		writeErr(w, 400, fmt.Sprintf("reps harus 1 sampai %d", maxReps))
		return
	}
	total := 0
	for _, n := range ns {
		total += n * reps
	}
	if total > maxWork {
		writeErr(w, 400, "beban terlalu besar: kurangi ukuran input atau pengulangan")
		return
	}

	mu.Lock()
	defer mu.Unlock()

	resp := benchResponse{Order: order, Shape: shape, Method: method, Reps: reps}
	iterMs := make([]float64, 0, len(ns))
	recMs := make([]float64, 0, len(ns))
	for _, n := range ns {
		res := RunBenchmark(students, n, order, shape, method, reps)
		resp.Results = append(resp.Results, res)
		iterMs = append(iterMs, res.IterMs)
		recMs = append(recMs, res.RecMs)
	}
	if method != "rec" {
		resp.IterFit = EstimateComplexity(ns, iterMs)
	}
	if method != "iter" {
		resp.RecFit = EstimateComplexity(ns, recMs)
	}
	pn := ns[0]
	if pn > 300 {
		pn = 300
	}
	root := BuildTree(students, pn, shape)
	resp.SameOrder = SameOrder(order, root)
	for i, nd := range Collect(Algos[order].Iter, root) {
		if i >= 40 {
			break
		}
		resp.Preview = append(resp.Preview, nd.Label)
	}
	writeJSON(w, 200, resp)
}

// RunBenchmark runs the benchmark for a given order, shape, and method.
func runCLI(order, shape, method string, reps int, sizes string) {
	ns, err := parseSizes(sizes)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	chk := BuildTree(students, 200, shape)
	fmt.Printf("Verifikasi urutan %s (iteratif == rekursif): %v\n\n", order, SameOrder(order, chk))
	fmt.Printf("%-8s %-10s %-14s %-14s %-8s\n", "n", "node", "iteratif(ms)", "rekursif(ms)", "rek/iter")
	iterMs, recMs := []float64{}, []float64{}
	for _, n := range ns {
		r := RunBenchmark(students, n, order, shape, method, reps)
		iterMs = append(iterMs, r.IterMs)
		recMs = append(recMs, r.RecMs)
		ratio := 0.0
		if r.IterMs > 0 {
			ratio = r.RecMs / r.IterMs
		}
		fmt.Printf("%-8d %-10d %-14.5f %-14.5f %-8.2f\n", r.N, r.Nodes, r.IterMs, r.RecMs, ratio)
	}
	if method != "rec" {
		f := EstimateComplexity(ns, iterMs)
		fmt.Printf("\nIteratif: slope=%.2f R2=%.3f %s\n", f.Slope, f.R2, f.Class)
	}
	if method != "iter" {
		f := EstimateComplexity(ns, recMs)
		fmt.Printf("Rekursif: slope=%.2f R2=%.3f %s\n", f.Slope, f.R2, f.Class)
	}
}

// Main func
func main() {
	csvPath := flag.String("csv", "StudentsPerformance.csv", "path dataset")
	addr := flag.String("addr", ":8080", "alamat server")
	static := flag.String("static", "web", "folder file website")
	cli := flag.Bool("cli", false, "mode terminal tanpa server")
	order := flag.String("order", "pre", "(cli) pre | in | post")
	shape := flag.String("shape", "h", "(cli) h | k")
	method := flag.String("method", "both", "(cli) iter | rec | both")
	reps := flag.Int("reps", 30, "(cli) pengulangan")
	sizes := flag.String("sizes", "1,10,100,500,1000,2000,5000,10000", "(cli) ukuran input")
	flag.Parse()

	var err error
	students, err = LoadCSV(*csvPath)
	if err != nil || len(students) == 0 {
		log.Fatalf("gagal membaca CSV %q: %v", *csvPath, err)
	}
	if *cli {
		runCLI(*order, *shape, *method, *reps, *sizes)
		return
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/api/benchmark", handleBenchmark)
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("ok")) })
	mux.Handle("/", http.FileServer(http.Dir(*static)))

	srv := &http.Server{
		Addr:              *addr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		WriteTimeout:      180 * time.Second,
	}
	log.Printf("server jalan di %s (data: %d baris)", *addr, len(students))
	log.Fatal(srv.ListenAndServe())
}
