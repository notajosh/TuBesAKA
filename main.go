// main.go: entry point. Menghubungkan logic di tree.go ke website lewat HTTP.
//
//	go run .                      -> server web di :8080 (menyajikan folder web/ + API)
//	go run . -cli -order post     -> mode terminal (tabel saja)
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

// Batas untuk melindungi server (situs bisa diakses publik lewat tunnel).
const (
	maxN     = 200000
	maxSizes = 40
	maxReps  = 200
	maxWork  = 300_000_000 // total (jumlah n x reps) per permintaan
)

var (
	students []Student
	mu       sync.Mutex // hanya satu benchmark berjalan, supaya pengukuran tidak saling mengganggu
)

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

func writeJSON(w http.ResponseWriter, code int, v interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, map[string]string{"error": msg})
}

// insertionSort: pengurutan manual (tanpa package sort). Cukup untuk <= 40 data.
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

func parseSizes(s string) ([]int, error) {
	var ns []int
	for _, p := range strings.Split(s, ",") {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		n, err := strconv.Atoi(p)
		if err != nil || n < 1 || n > maxN {
			return nil, fmt.Errorf("input size must be an integer from 1 to %d (found %q)", maxN, p)
		}
		ns = append(ns, n)
	}
	if len(ns) == 0 {
		return nil, fmt.Errorf("enter at least one input size")
	}
	insertionSort(ns)
	uniq := ns[:1]
	for _, n := range ns[1:] {
		if n != uniq[len(uniq)-1] {
			uniq = append(uniq, n)
		}
	}
	if len(uniq) > maxSizes {
		return nil, fmt.Errorf("at most %d input sizes", maxSizes)
	}
	return uniq, nil
}

func handleBenchmark(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	order, shape, method := q.Get("order"), q.Get("shape"), q.Get("method")
	if _, ok := Algos[order]; !ok {
		writeErr(w, 400, "order must be pre, in, or post")
		return
	}
	if shape != "h" && shape != "k" {
		writeErr(w, 400, "shape must be h or k")
		return
	}
	if method != "iter" && method != "rec" && method != "both" {
		writeErr(w, 400, "method must be iter, rec, or both")
		return
	}
	ns, err := parseSizes(q.Get("sizes"))
	if err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	reps, err := strconv.Atoi(q.Get("reps"))
	if err != nil || reps < 1 || reps > maxReps {
		writeErr(w, 400, fmt.Sprintf("reps must be between 1 and %d", maxReps))
		return
	}
	total := 0
	for _, n := range ns {
		total += n * reps
	}
	if total > maxWork {
		writeErr(w, 400, "workload too large: reduce input sizes or repetitions")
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

	// verifikasi kebenaran + pratinjau urutan kunjungan (maks. 300 mahasiswa)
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

// ---------- Tree view API: struktur pohon + urutan kunjungan untuk visualisasi ----------

type treeNode struct {
	ID       int     `json:"id"`
	Label    string  `json:"label"`
	Level    int     `json:"level"` // 0 University, 1 Program, 2 Major, 3 Class, 4 Student
	Left     int     `json:"left"`  // anak pertama (-1 jika tidak ada)
	Right    int     `json:"right"` // saudara berikutnya (-1 jika tidak ada)
	Students int     `json:"students"`
	Avg      float64 `json:"avg"`
}

type treeResponse struct {
	N         int        `json:"n"`
	Order     string     `json:"order"`
	Nodes     []treeNode `json:"nodes"`
	IterOrder []int      `json:"iterOrder"`
	RecOrder  []int      `json:"recOrder"`
	SameOrder bool       `json:"sameOrder"`
}

const maxTreeN = 60

func handleTree(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	order := q.Get("order")
	if _, ok := Algos[order]; !ok {
		writeErr(w, 400, "order must be pre, in, or post")
		return
	}
	n, err := strconv.Atoi(q.Get("n"))
	if err != nil || n < 1 || n > maxTreeN {
		writeErr(w, 400, fmt.Sprintf("n must be between 1 and %d", maxTreeN))
		return
	}
	root := BuildHierarchy(students, n)

	// beri ID (urutan preorder, iteratif) dan level hierarki tiap node
	type item struct {
		n  *Node
		lv int
	}
	ids := map[*Node]int{}
	level := map[*Node]int{}
	var list []*Node
	st := []item{{root, 0}}
	for len(st) > 0 {
		cur := st[len(st)-1]
		st = st[:len(st)-1]
		ids[cur.n] = len(list)
		level[cur.n] = cur.lv
		list = append(list, cur.n)
		if cur.n.Right != nil {
			st = append(st, item{cur.n.Right, cur.lv}) // saudara: level sama
		}
		if cur.n.Left != nil {
			st = append(st, item{cur.n.Left, cur.lv + 1}) // anak: level + 1
		}
	}

	// jumlah mahasiswa dan rata-rata di bawah tiap node (lewat postorder iteratif)
	cnt := map[*Node]int{}
	sum := map[*Node]float64{}
	PostorderIter(root, func(x *Node) {
		self, val := 0, 0.0
		if level[x] == 4 {
			self, val = 1, x.Val
		}
		cnt[x] = self + cnt[x.Left] + cnt[x.Right]
		sum[x] = val + sum[x.Left] + sum[x.Right]
	})

	resp := treeResponse{N: n, Order: order}
	for _, x := range list {
		tn := treeNode{ID: ids[x], Label: x.Label, Level: level[x], Left: -1, Right: -1}
		if x.Left != nil {
			tn.Left = ids[x.Left]
			tn.Students = cnt[x.Left] // keturunan x = seluruh subpohon kiri
			if tn.Students > 0 {
				tn.Avg = sum[x.Left] / float64(tn.Students)
			}
		}
		if x.Right != nil {
			tn.Right = ids[x.Right]
		}
		if level[x] == 4 {
			tn.Students, tn.Avg = 1, x.Val
		}
		resp.Nodes = append(resp.Nodes, tn)
	}

	toIDs := func(ns []*Node) []int {
		out := make([]int, len(ns))
		for i, x := range ns {
			out[i] = ids[x]
		}
		return out
	}
	resp.IterOrder = toIDs(Collect(Algos[order].Iter, root))
	resp.RecOrder = toIDs(Collect(Algos[order].Rec, root))
	resp.SameOrder = SameOrder(order, root)
	writeJSON(w, 200, resp)
}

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
	mux.HandleFunc("/api/tree", handleTree)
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
