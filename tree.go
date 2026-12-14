// Main Traversal Binary Tree Logic
package main

import (
	"encoding/csv"
	"fmt"
	"math"
	"os"
	"strconv"
	"time"
)

// Data Structures

// Node Struct
type Node struct {
	Label string
	Val   float64 // avg value of Student (Math, Reading, Writing)
	Left  *Node
	Right *Node

	last *Node            // last child (for appendChild)
	kids map[string]*Node // search child based on label (for addChild)
}

// Student Struct
type Student struct {
	Gender, Group, Edu, Lunch, Prep string
	Math, Reading, Writing          int
}

// Data & Functions

// To load CSV dataset of students, returning a slice of Student structs.
func LoadCSV(path string) ([]Student, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	rows, err := csv.NewReader(f).ReadAll()
	if err != nil {
		return nil, err
	}
	var out []Student
	for i, r := range rows {
		if i == 0 || len(r) < 8 {
			continue // lewati header / baris rusak
		}
		m, _ := strconv.Atoi(r[5])
		rd, _ := strconv.Atoi(r[6])
		w, _ := strconv.Atoi(r[7])
		out = append(out, Student{r[0], r[1], r[2], r[3], r[4], m, rd, w})
	}
	return out, nil
}

// Limit x to the range [0, 100] (for student scores).
func clamp(x int) int {
	if x < 0 {
		return 0
	}
	if x > 100 {
		return 100
	}
	return x
}

// rowAt returns the student at index i. For i >= len(data), a synthetic student is created
func rowAt(data []Student, i int) Student {
	if i < len(data) {
		return data[i]
	}
	b := data[(i*7919)%len(data)]
	j := (i*31)%11 - 5
	b.Math, b.Reading, b.Writing = clamp(b.Math+j), clamp(b.Reading+j), clamp(b.Writing+j)
	return b
}

// avg returns the average score of a student.
func avg(s Student) float64 { return float64(s.Math+s.Reading+s.Writing) / 3 }

// To add a child node with a given label to a parent node, creating it if necessary.
func addChild(p *Node, label string) *Node {
	if p.kids == nil {
		p.kids = map[string]*Node{}
	}
	if c, ok := p.kids[label]; ok {
		return c
	}
	c := &Node{Label: label}
	p.kids[label] = c
	appendChild(p, c)
	return c
}

func appendChild(p, c *Node) {
	if p.Left == nil {
		p.Left = c
	} else {
		p.last.Right = c
	}
	p.last = c
}

// To build a Hierarchy tree of students based on their attributes, returning the root node.
func BuildHierarchy(data []Student, n int) *Node {
	root := &Node{Label: "Universitas"}
	for i := 0; i < n; i++ {
		s := rowAt(data, i)
		prodi := addChild(root, "Prodi "+s.Group[len(s.Group)-1:])
		jurusan := addChild(prodi, s.Edu)
		kelas := addChild(jurusan, "Prep: "+s.Prep)
		mhs := &Node{
			Label: fmt.Sprintf("Mhs %d (%s, rata2 %.1f)", i+1, s.Gender, avg(s)),
			Val:   avg(s),
		}
		appendChild(kelas, mhs)
	}
	return root
}

// To build a Skewed tree of students (worst-case scenario), returning the root node.
func BuildSkewed(data []Student, n int) *Node {
	root := &Node{Label: "Mhs 1", Val: avg(rowAt(data, 0))}
	cur := root
	for i := 1; i < n; i++ {
		nx := &Node{Label: fmt.Sprintf("Mhs %d", i+1), Val: avg(rowAt(data, i))}
		cur.Right = nx
		cur = nx
	}
	return root
}

// To count the number of nodes in a tree, returning the count.
func CountNodes(root *Node) int {
	if root == nil {
		return 0
	}
	cnt, st := 0, []*Node{root}
	for len(st) > 0 {
		x := st[len(st)-1]
		st = st[:len(st)-1]
		cnt++
		if x.Right != nil {
			st = append(st, x.Right)
		}
		if x.Left != nil {
			st = append(st, x.Left)
		}
	}
	return cnt
}

// Recursive Traversal Functions (Preorder, Inorder, Postorder) and Iterative Traversal Functions

type Visit func(*Node)
type Traverse func(root *Node, visit Visit)

func PreorderRec(n *Node, v Visit) {
	if n == nil {
		return
	}
	v(n)
	PreorderRec(n.Left, v)
	PreorderRec(n.Right, v)
}

func InorderRec(n *Node, v Visit) {
	if n == nil {
		return
	}
	InorderRec(n.Left, v)
	v(n)
	InorderRec(n.Right, v)
}

func PostorderRec(n *Node, v Visit) {
	if n == nil {
		return
	}
	PostorderRec(n.Left, v)
	PostorderRec(n.Right, v)
	v(n)
}

// Iterative Traversal Functions (Preorder, Inorder, Postorder)

func PreorderIter(root *Node, v Visit) {
	if root == nil {
		return
	}
	st := []*Node{root}
	for len(st) > 0 {
		n := st[len(st)-1]
		st = st[:len(st)-1]
		v(n)
		if n.Right != nil {
			st = append(st, n.Right) // Right dulu supaya Left keluar lebih dulu
		}
		if n.Left != nil {
			st = append(st, n.Left)
		}
	}
}

func InorderIter(root *Node, v Visit) {
	var st []*Node
	cur := root
	for cur != nil || len(st) > 0 {
		for cur != nil { // turun sejauh mungkin ke kiri
			st = append(st, cur)
			cur = cur.Left
		}
		cur = st[len(st)-1]
		st = st[:len(st)-1]
		v(cur)
		cur = cur.Right
	}
}

func PostorderIter(root *Node, v Visit) {
	var st []*Node
	var last *Node
	cur := root
	for cur != nil || len(st) > 0 {
		if cur != nil {
			st = append(st, cur)
			cur = cur.Left
			continue
		}
		top := st[len(st)-1]
		if top.Right != nil && last != top.Right {
			cur = top.Right
		} else {
			v(top)
			last = top
			st = st[:len(st)-1]
		}
	}
}

// Algos maps traversal orders to their corresponding recursive and iterative functions.
var Algos = map[string]struct{ Rec, Iter Traverse }{
	"pre":  {PreorderRec, PreorderIter},
	"in":   {InorderRec, InorderIter},
	"post": {PostorderRec, PostorderIter},
}

// Collect returns a slice of nodes visited in the order defined by the traversal function t.
func Collect(t Traverse, root *Node) []*Node {
	var out []*Node
	t(root, func(n *Node) { out = append(out, n) })
	return out
}

// SameOrder checks if the recursive and iterative traversals produce the same order of nodes for a given traversal order.
func SameOrder(order string, root *Node) bool {
	a := Collect(Algos[order].Rec, root)
	b := Collect(Algos[order].Iter, root)
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// Time Measurement and Benchmarking

var sink float64 // To prevent compiler optimizations from removing the work done in traversal functions, we use a global variable `sink` to store values processed during traversal. This ensures that the traversal functions are actually executed and their results are used, preventing the compiler from optimizing away the code.

// To perform work on a node during traversal, we define the `work` function that takes a node as input and adds its value to the global `sink` variable. This simulates some processing on each node and ensures that the traversal functions are not optimized away by the compiler.
func work(n *Node) { sink += n.Val }

// Measure runs a function f for a specified number of repetitions reps and returns the average execution time in milliseconds. It first runs f once to warm up the system, then measures the time taken to execute f reps times, and finally calculates the average time per execution in milliseconds.
func Measure(f func(), reps int) float64 {
	f() // pemanasan
	start := time.Now()
	for i := 0; i < reps; i++ {
		f()
	}
	return float64(time.Since(start).Nanoseconds()) / float64(reps) / 1e6
}

// Result struct to hold benchmark results for a specific tree size n, including the number of nodes and execution times for iterative and recursive traversals.
type Result struct {
	N      int     `json:"n"`
	Nodes  int     `json:"nodes"`
	IterMs float64 `json:"iterMs"`
	RecMs  float64 `json:"recMs"`
}

// BuildTree constructs a tree of students based on the specified shape ("k" for skewed or any other value for hierarchical) and returns the root node of the tree. It uses the BuildSkewed or BuildHierarchy functions to create the tree structure based on the provided student data and the desired number of nodes n.
func BuildTree(data []Student, n int, shape string) *Node {
	if shape == "k" {
		return BuildSkewed(data, n)
	}
	return BuildHierarchy(data, n)
}

// RunBenchmark runs the benchmark for a given order, shape, and method. It builds a tree of students based on the specified shape and size n, then measures the execution time of the specified traversal method (iterative or recursive) for the given order (preorder, inorder, or postorder). The results are returned in a Result struct containing the number of nodes and execution times for both iterative and recursive traversals.
func RunBenchmark(data []Student, n int, order, shape, method string, reps int) Result {
	root := BuildTree(data, n, shape)
	a := Algos[order]
	res := Result{N: n, Nodes: CountNodes(root)}
	if method != "rec" {
		res.IterMs = Measure(func() { a.Iter(root, work) }, reps)
	}
	if method != "iter" {
		res.RecMs = Measure(func() { a.Rec(root, work) }, reps)
	}
	return res
}

// Complexity Estimation Classification

// Fit Struct holds the results of a complexity estimation, including whether the fit is valid, the slope of the fitted line, the R-squared value, and a classification of the complexity based on the slope.
type Fit struct {
	Valid bool    `json:"valid"`
	Slope float64 `json:"slope"`
	R2    float64 `json:"r2"`
	Class string  `json:"class"`
}

// classify returns a string classification of the complexity based on the slope of the fitted line. It uses predefined thresholds to categorize the complexity into different classes, such as O(1), O(n), O(n log n), O(n²), or greater than O(n²).
func classify(s float64) string {
	switch {
	case s < 0.5:
		return "≈ O(1) / O(log n)"
	case s < 1.25:
		return "≈ O(n) (linier)"
	case s < 1.75:
		return "≈ O(n log n)"
	case s < 2.5:
		return "≈ O(n²) (kuadratik)"
	default:
		return "lebih dari O(n²)"
	}
}

// EstimateComplexity estimates the complexity of a traversal method based on the sizes of the trees (ns) and the corresponding execution times (ms). It performs a logarithmic transformation of the sizes and times, calculates the slope and R-squared value of the fitted line, and classifies the complexity based on the slope. The results are returned in a Fit struct containing the validity of the fit, slope, R-squared value, and complexity classification.
func EstimateComplexity(ns []int, ms []float64) Fit {
	var xs, ys []float64
	for i := range ns {
		if ns[i] >= 100 && ms[i] > 0 {
			xs = append(xs, math.Log(float64(ns[i])))
			ys = append(ys, math.Log(ms[i]))
		}
	}
	if len(xs) < 3 {
		return Fit{Class: "data kurang (butuh minimal 3 ukuran dengan n ≥ 100)"}
	}
	var mx, my float64
	for i := range xs {
		mx += xs[i]
		my += ys[i]
	}
	k := float64(len(xs))
	mx, my = mx/k, my/k
	var sxx, sxy, syy float64
	for i := range xs {
		dx, dy := xs[i]-mx, ys[i]-my
		sxx += dx * dx
		sxy += dx * dy
		syy += dy * dy
	}
	if sxx == 0 {
		return Fit{Class: "ukuran input tidak bervariasi"}
	}
	slope := sxy / sxx
	r2 := 1.0
	if syy > 0 {
		r2 = sxy * sxy / (sxx * syy)
	}
	return Fit{Valid: true, Slope: slope, R2: r2, Class: classify(slope)}
}
