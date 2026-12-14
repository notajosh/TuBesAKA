# 🌳 Binary Tree Traversal: Iterative vs Recursive

This is a web application that compares the running time of **iterative** and **recursive** binary tree traversal (preorder, inorder, and postorder). It models an academic hierarchy built from the *Students Performance in Exams* dataset and measures how both algorithms scale as the input size grows. It is built as a Final Project (*Tugas Besar*) for the Algorithm Complexity Analysis course, S1 Informatics study program, School of Informatics, Telkom University.

All algorithm and measurement logic is written in **Go** (standard library only). The website is plain **HTML, CSS, and JavaScript** with **Bootstrap**. Running times are measured by the Go program on the server, not in the browser.

---

## ✨ Main Features

1. **Free Input Sizes**
   * Enter any list of sizes `n` (1 to 200,000), for example `1,10,100,5000`.
   * Presets for small, standard, and large runs.

2. **Algorithm Selection**
   * Choose **Iterative**, **Recursive**, or **Both**.
   * Choose **Preorder**, **Inorder**, or **Postorder**.
   * Choose the tree shape: the **academic hierarchy** or a **skewed tree** (worst case).

3. **Running Time Results**
   * A table of average running time per traversal (ms), the recursive/iterative ratio, and time per node (ns/node).
   * Each size is repeated several times (configurable) to reduce measurement noise.

4. **Graphs**
   * Running time vs `n`, with an optional log-log scale.
   * Time per node vs `n` (a flat line indicates linear growth).

5. **Complexity Class**
   * Theoretical time and space complexity of both algorithms.
   * An empirical estimate from the measured data using a log-log regression (slope and R²).

6. **Correctness Check**
   * The Go program verifies that the iterative and recursive traversals visit nodes in the same order.
   * The first 40 nodes of the visit order are shown.

7. **Automatic Updates**
   * Results are computed when the page opens and again whenever an input changes.

---

## 🧩 Data Structure

The hierarchy is stored as a **binary tree** using the *left-child right-sibling* representation: `Left` points to the first child and `Right` points to the next sibling.

| Level | Source column in the dataset |
|-------|------------------------------|
| University (root) | none |
| Program | `race/ethnicity` (group A to E) |
| Major | `parental level of education` |
| Class | `test preparation course` |
| Student (leaf) | one row, storing the average of the three scores |

The dataset has 1,000 rows. For `n > 1000`, additional students are generated synthetically by repeating rows with a deterministic variation of ±5 points (kept within 0 to 100).

---

## ⚙️ Algorithms and Complexity

| Order | Recursive | Iterative |
|-------|-----------|-----------|
| Preorder | `visit(n); pre(left); pre(right)` | explicit stack: pop, visit, push right then left |
| Inorder | `in(left); visit(n); in(right)` | explicit stack and a `current` pointer going left |
| Postorder | `post(left); post(right); visit(n)` | explicit stack and a `lastVisited` pointer |

| | Recursive | Iterative |
|---|-----------|-----------|
| Time | Θ(n), from T(n) = T(k) + T(n−k−1) + c | Θ(n), each node is pushed and popped once |
| Space | O(h), call stack | O(h), explicit stack |

Here `h` is the tree height. Both algorithms belong to the same complexity class, so the differences seen in the graphs come from constant factors (function call overhead vs. stack operations).

The input sizes are sorted with a manual insertion sort, and no `sort` or other search/sort package is used.

---

## 🔌 API

```
GET /api/benchmark?sizes=1,10,100&method=both&order=pre&shape=h&reps=30
```

| Parameter | Values |
|-----------|--------|
| `sizes` | comma-separated integers, 1 to 200,000 (at most 40 sizes) |
| `method` | `iter`, `rec`, or `both` |
| `order` | `pre`, `in`, or `post` |
| `shape` | `h` (academic hierarchy) or `k` (skewed) |
| `reps` | repetitions per size, 1 to 200 |

The response contains the measured times, the estimated complexity fit for each algorithm, the correctness check, and a visit-order preview. `GET /healthz` returns `ok`.

---

## 📂 Repository Structure

```
aka-tree/
├── tree.go                  # Core logic: tree, traversals, timing, complexity estimate
├── main.go                  # Entry point: HTTP server, API, and CLI mode
├── go.mod
├── StudentsPerformance.csv  # Dataset
├── Dockerfile
├── docker-compose.yml
└── web/
    ├── index.html           # Page (Bootstrap)
    ├── app.js               # Calls the API, renders tables and charts
    └── style.css
```

---

## 🚀 Installation and Running the Program

### Prerequisites
* [Go](https://go.dev/dl/) 1.22 or newer, **or** Docker with Docker Compose.
* An internet connection in the browser, because Bootstrap and Chart.js are loaded from a CDN.

### Run with Go
1. *Clone* this repository:
   ```bash
   git clone https://github.com/<username>/<repository>.git
   cd <repository>
   ```
2. Start the server:
   ```bash
   go run .
   ```
3. Open `http://localhost:8080`.

### Run in the terminal only (CLI)
```bash
go run . -cli -order pre -method both -sizes 1,10,100,1000,10000 -reps 30
```

### Run with Docker
```bash
docker compose up -d --build
```
The container listens on port `8080`. Change the host port in the `ports` entry of `docker-compose.yml` (for example `127.0.0.1:<host-port>:8080`) if it conflicts with another service, then point a reverse proxy or a Cloudflare Tunnel to that port.

---

## 📝 Usage Notes

* Only one benchmark runs at a time on the server, so concurrent requests are queued to keep measurements accurate.
* Very small sizes (n < 100) give near-zero times and are noisy. The complexity estimate only uses points with `n ≥ 100` and needs at least three of them.
* The estimated class is an empirical approximation from the log-log slope, not a formal proof.
* Limits protect the server: `n ≤ 200,000`, at most 40 sizes, and `reps ≤ 200`.

---

## 🧑‍💻 Developers
* Joshua Prasetyo Sadewo Paundu (103012530050)
* Arrizal Rizqi Ramadhan (103012500208)