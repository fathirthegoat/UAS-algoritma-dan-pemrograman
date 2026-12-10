package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sort"
	"sync"
)

// ===== Pengaturan =====

const (
	Size    = 5        // ukuran papan (5x5)
	WinLen  = 4        // jumlah tanda berturut-turut untuk menang (ubah ke 5 untuk aturan ketat)
	Cells   = Size * Size
	AIDepth = 4        // kedalaman pencarian AI (makin besar makin pintar, tapi makin lambat)
)

// ===== Logika Game =====

type Game struct {
	Board  [Cells]string  `json:"board"`
	Size   int            `json:"size"`
	WinLen int            `json:"winLen"`
	Turn   string         `json:"turn"`
	Winner string         `json:"winner"` // "", "X", "O", "Seri"
	Line   []int          `json:"line"`
	VsAI   bool           `json:"vsAI"`
	Scores map[string]int `json:"scores"`
}

var (
	game = newGame(true)
	mu   sync.Mutex

	winLines  [][]int      // semua kemungkinan garis kemenangan
	moveOrder []int        // urutan pencarian AI: dari tengah ke pinggir
	weights   [WinLen]int  // bobot heuristik berdasarkan jumlah tanda dalam satu garis
)

func init() {
	// Buat semua garis kemenangan (horizontal, vertikal, dua diagonal)
	dirs := [][2]int{{0, 1}, {1, 0}, {1, 1}, {1, -1}}
	for r := 0; r < Size; r++ {
		for c := 0; c < Size; c++ {
			for _, d := range dirs {
				er, ec := r+(WinLen-1)*d[0], c+(WinLen-1)*d[1]
				if er < 0 || er >= Size || ec < 0 || ec >= Size {
					continue
				}
				line := make([]int, WinLen)
				for k := 0; k < WinLen; k++ {
					line[k] = (r+k*d[0])*Size + (c + k*d[1])
				}
				winLines = append(winLines, line)
			}
		}
	}

	// Urutan langkah: prioritaskan petak yang dekat tengah (membuat pruning lebih efektif)
	for i := 0; i < Cells; i++ {
		moveOrder = append(moveOrder, i)
	}
	mid := Size / 2
	dist := func(i int) int {
		r, c := i/Size-mid, i%Size-mid
		if r < 0 {
			r = -r
		}
		if c < 0 {
			c = -c
		}
		return r + c
	}
	sort.SliceStable(moveOrder, func(a, b int) bool { return dist(moveOrder[a]) < dist(moveOrder[b]) })

	// Bobot heuristik: 1 tanda = 1, 2 tanda = 10, 3 tanda = 100, ...
	w := 1
	for n := 1; n < WinLen; n++ {
		weights[n] = w
		w *= 10
	}
}

func newGame(vsAI bool) *Game {
	return &Game{
		Size:   Size,
		WinLen: WinLen,
		Turn:   "X",
		VsAI:   vsAI,
		Scores: map[string]int{"X": 0, "O": 0, "Seri": 0},
	}
}

// checkWinner mengembalikan "X", "O", "Seri", atau "" (belum selesai)
func checkWinner(b *[Cells]string) (string, []int) {
	for _, l := range winLines {
		p := b[l[0]]
		if p == "" {
			continue
		}
		ok := true
		for _, idx := range l[1:] {
			if b[idx] != p {
				ok = false
				break
			}
		}
		if ok {
			return p, l
		}
	}
	for _, c := range b {
		if c == "" {
			return "", nil
		}
	}
	return "Seri", nil
}

// evaluate memberi skor posisi untuk AI ("O" positif, "X" negatif)
func evaluate(b *[Cells]string) int {
	score := 0
	for _, l := range winLines {
		o, x := 0, 0
		for _, idx := range l {
			switch b[idx] {
			case "O":
				o++
			case "X":
				x++
			}
		}
		if o > 0 && x > 0 {
			continue // garis terblokir
		}
		if o > 0 {
			score += weights[o]
		} else if x > 0 {
			score -= weights[x]
		}
	}
	return score
}

const winScore = 100000

// search: minimax dengan alpha-beta pruning dan batas kedalaman
func search(b *[Cells]string, depth int, isO bool, alpha, beta int) int {
	switch w, _ := checkWinner(b); w {
	case "O":
		return winScore - depth
	case "X":
		return depth - winScore
	case "Seri":
		return 0
	}
	if depth >= AIDepth {
		return evaluate(b)
	}

	if isO {
		best := -1 << 30
		for _, i := range moveOrder {
			if b[i] != "" {
				continue
			}
			b[i] = "O"
			s := search(b, depth+1, false, alpha, beta)
			b[i] = ""
			if s > best {
				best = s
			}
			if best > alpha {
				alpha = best
			}
			if alpha >= beta {
				break
			}
		}
		return best
	}

	best := 1 << 30
	for _, i := range moveOrder {
		if b[i] != "" {
			continue
		}
		b[i] = "X"
		s := search(b, depth+1, true, alpha, beta)
		b[i] = ""
		if s < best {
			best = s
		}
		if best < beta {
			beta = best
		}
		if alpha >= beta {
			break
		}
	}
	return best
}

func bestMove(b [Cells]string) int {
	best, move := -1<<30, -1
	for _, i := range moveOrder {
		if b[i] != "" {
			continue
		}
		b[i] = "O"
		s := search(&b, 1, false, best, 1<<30)
		b[i] = ""
		if move == -1 || s > best {
			best, move = s, i
		}
	}
	return move
}

func (g *Game) place(i int) {
	g.Board[i] = g.Turn
	w, line := checkWinner(&g.Board)
	if w != "" {
		g.Winner, g.Line = w, line
		g.Scores[w]++
		return
	}
	if g.Turn == "X" {
		g.Turn = "O"
	} else {
		g.Turn = "X"
	}
}

// ===== HTTP Handlers =====

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}

func stateHandler(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	defer mu.Unlock()
	writeJSON(w, game)
}

func moveHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "gunakan POST", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		Index int `json:"index"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Index < 0 || req.Index >= Cells {
		http.Error(w, "langkah tidak valid", http.StatusBadRequest)
		return
	}

	mu.Lock()
	defer mu.Unlock()

	if game.Winner != "" || game.Board[req.Index] != "" {
		http.Error(w, "langkah tidak valid", http.StatusBadRequest)
		return
	}
	game.place(req.Index)

	// Giliran komputer
	if game.VsAI && game.Winner == "" && game.Turn == "O" {
		if m := bestMove(game.Board); m >= 0 {
			game.place(m)
		}
	}
	writeJSON(w, game)
}

func resetHandler(w http.ResponseWriter, r *http.Request) {
	var req struct {
		VsAI      bool `json:"vsAI"`
		KeepScore bool `json:"keepScore"`
	}
	json.NewDecoder(r.Body).Decode(&req)

	mu.Lock()
	defer mu.Unlock()

	old := game.Scores
	game = newGame(req.VsAI)
	if req.KeepScore {
		game.Scores = old
	}
	writeJSON(w, game)
}

func indexHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprint(w, page)
}

func main() {
	http.HandleFunc("/", indexHandler)
	http.HandleFunc("/api/state", stateHandler)
	http.HandleFunc("/api/move", moveHandler)
	http.HandleFunc("/api/reset", resetHandler)

	addr := ":8080"
	log.Printf("Tic Tac Toe %dx%d (menang = %d berturut-turut) di http://localhost%s", Size, Size, WinLen, addr)
	log.Fatal(http.ListenAndServe(addr, nil))
}

// ===== Tampilan (HTML + CSS + JS) =====

const page = `<!DOCTYPE html>
<html lang="id">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Tic Tac Toe 5x5 - Go</title>
<style>
  :root { --bg:#f4f5f7; --card:#fff; --text:#1c1e21; --muted:#6b7280; --x:#2563eb; --o:#e11d48; --win:#fde68a; --line:#d1d5db; }
  @media (prefers-color-scheme: dark) {
    :root { --bg:#0f1115; --card:#1a1d24; --text:#f1f2f4; --muted:#9ca3af; --x:#60a5fa; --o:#fb7185; --win:#854d0e; --line:#374151; }
  }
  * { box-sizing: border-box; }
  body { margin:0; min-height:100vh; display:flex; align-items:center; justify-content:center;
         background:var(--bg); color:var(--text); font-family:system-ui,sans-serif; }
  .card { background:var(--card); padding:24px; border-radius:16px; width:min(480px,96vw);
          box-shadow:0 4px 24px rgba(0,0,0,.12); text-align:center; }
  h1 { margin:0 0 4px; font-size:1.4rem; }
  .rule { margin:0 0 12px; color:var(--muted); font-size:.85rem; }
  .mode { display:flex; gap:8px; justify-content:center; margin-bottom:12px; }
  .mode button { flex:1; padding:8px; border:1px solid var(--line); background:transparent; color:var(--text);
                 border-radius:8px; cursor:pointer; font-size:.9rem; }
  .mode button.active { background:var(--x); color:#fff; border-color:var(--x); }
  #status { margin:8px 0 14px; font-weight:600; min-height:1.5em; }
  .board { display:grid; gap:6px; }
  .cell { aspect-ratio:1; font-size:clamp(1.4rem,7vw,2.4rem); font-weight:700; border:none; border-radius:10px;
          background:var(--bg); cursor:pointer; color:var(--text); padding:0; }
  .cell:hover:not(:disabled) { filter:brightness(.93); }
  .cell:disabled { cursor:default; }
  .cell.X { color:var(--x); } .cell.O { color:var(--o); }
  .cell.win { background:var(--win); }
  .scores { display:flex; justify-content:space-around; margin:16px 0; color:var(--muted); font-size:.9rem; }
  .scores b { display:block; font-size:1.3rem; color:var(--text); }
  .actions button { width:100%; padding:10px; border:none; border-radius:8px; background:var(--x);
                    color:#fff; font-size:1rem; cursor:pointer; margin-top:4px; }
</style>
</head>
<body>
<div class="card">
  <h1>Tic Tac Toe 5×5</h1>
  <p class="rule" id="rule"></p>
  <div class="mode">
    <button id="ai" onclick="setMode(true)">Lawan Komputer</button>
    <button id="pvp" onclick="setMode(false)">2 Pemain</button>
  </div>
  <div id="status"></div>
  <div class="board" id="board"></div>
  <div class="scores">
    <div>X<b id="sx">0</b></div>
    <div>Seri<b id="ss">0</b></div>
    <div>O<b id="so">0</b></div>
  </div>
  <div class="actions"><button onclick="newRound()">Main Lagi</button></div>
</div>

<script>
let g = null;
let busy = false;
const boardEl = document.getElementById('board');

function buildBoard() {
  boardEl.style.gridTemplateColumns = 'repeat(' + g.size + ', 1fr)';
  boardEl.innerHTML = '';
  for (let i = 0; i < g.size * g.size; i++) {
    const b = document.createElement('button');
    b.className = 'cell';
    b.onclick = () => move(i);
    boardEl.appendChild(b);
  }
  document.getElementById('rule').textContent =
    'Susun ' + g.winLen + ' tanda berturut-turut (horizontal, vertikal, atau diagonal)';
}

async function api(path, body) {
  const res = await fetch(path, body === undefined ? {} : {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(body)
  });
  if (!res.ok) return null;
  return res.json();
}

async function move(i) {
  if (busy) return;
  busy = true;
  document.getElementById('status').textContent = g.vsAI ? 'Komputer berpikir...' : '';
  const s = await api('/api/move', { index: i });
  busy = false;
  if (s) g = s;
  render();
}

async function newRound() {
  g = await api('/api/reset', { vsAI: g.vsAI, keepScore: true });
  render();
}

async function setMode(vsAI) {
  g = await api('/api/reset', { vsAI: vsAI, keepScore: false });
  render();
}

function render() {
  if (boardEl.children.length !== g.size * g.size) buildBoard();
  const cells = boardEl.children;
  for (let i = 0; i < cells.length; i++) {
    const v = g.board[i];
    cells[i].textContent = v;
    cells[i].className = 'cell ' + v + (g.line && g.line.includes(i) ? ' win' : '');
    cells[i].disabled = v !== '' || g.winner !== '';
  }
  let text;
  if (g.winner === 'Seri') text = 'Hasil seri!';
  else if (g.winner) text = 'Pemenang: ' + g.winner + ' 🎉';
  else text = 'Giliran: ' + g.turn;
  document.getElementById('status').textContent = text;
  document.getElementById('sx').textContent = g.scores.X;
  document.getElementById('so').textContent = g.scores.O;
  document.getElementById('ss').textContent = g.scores.Seri;
  document.getElementById('ai').classList.toggle('active', g.vsAI);
  document.getElementById('pvp').classList.toggle('active', !g.vsAI);
}

api('/api/state').then(s => { g = s; render(); });
</script>
</body>
</html>`