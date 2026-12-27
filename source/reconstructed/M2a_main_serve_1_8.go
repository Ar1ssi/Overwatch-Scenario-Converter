package main

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"time"
)

// serve builds the HTTP mux for the web UI (ui_754fa0.html = page).
// Route prefix: "/" + base + "/" (concat at L388). Route strings verified from rodata.
// Closures serve_func9..serve_func20 are written by the other agent (main.go serve body
// tail + main); they are referenced here by those names.
//
// ??? base: the parameter is a string; its meaning (token / path segment) is unknown.
// ??? return type: http.Handler assumed (returns itab + closure over mux, see serve_func20).
func (a *app) serve(base string) http.Handler { // L2660 region of main.go
	mux := new(http.ServeMux) // L2660
	prefix := "/" + base + "/" // L388

	// func6: ok(i) bounds check over a.Items (app+0x28 slice, len at +0x30). Used as X0 by
	// func10..func13 (serve_func10..13 capture it).
	func6 := func(i int) bool { // L463
		return i >= 0 && i < len(a.Items)
	}
	_ = func6 // used by serve_func10..13 placeholders

	// func5 (inlined generator) / func5.func1: generic JSON POST wrapper reused by many routes.
	// Closure context: X0 = a, X1 = fn func(req) string, X2 = name string.
	postJSON := func(name string, fn func(q req) string) http.HandlerFunc { // L443
		return func(w http.ResponseWriter, r *http.Request) { // func5.func1
			var q req // L444
			if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 40<<20)).Decode(&q); err != nil { // L445-446 (0x2800000 = 40 MiB)
				http.Error(w, "bad request", 400) // L446
				return
			}
			a.Lock()         // L449
			defer a.Unlock() // L450 (deferwrap1)
			msg := fn(q)     // L451
			if msg == "" && name != "copy" && name != "rescan" { // L452-453
				if err := a.save(); err != nil { // L453
					msg = "Couldn't save your list: " + err.Error() // L454
				}
			}
			st := a.state() // L457 map[string]any
			st["error"] = msg // L458
			w.Header().Set("Content-Type", "application/json") // L459
			json.NewEncoder(w).Encode(st)                      // L460
		}
	}

	// func7: "POST add" handler (name len 3 in rodata: "add").
	func7 := func(q req) string { // L464
		for _, f := range a.found { // L466
			if f.ID == q.ID { // L467
				text, room, err := readSce(f.ID) // L468 ??? readSce returns 3 words + error
				if err != nil {                  // L469
					return "Can't read that file any more." // L470
				}
				return a.add(f.Name, text, room) // L472 ??? add signature inferred
			}
		}
		return "That scenario isn't there any more. Try Rescan." // L475
	}

	// func8: "POST upload" handler.
	func8 := func(q req) string { // L477
		id := strings.TrimSuffix(q.ID, ".sce") // L478 (strings.HasSuffix ".sce" inlined)
		return a.add(id, stripMap(q.Name), findRoom(q.Name)) // L478 ??? findRoom returns 1 word
	}

	// GET "/" + base + "/{$}": index page. func1.
	mux.HandleFunc("GET "+prefix+"{$}", func(w http.ResponseWriter, r *http.Request) { // L395
		w.Header().Set("Content-Type", "text/html; charset=utf-8") // L396
		w.Header().Set("Cache-Control", "no-store")                // L397
		io.WriteString(w, page)                                    // L398 page = ui_754fa0.html
	})

	// GET state: func2
	mux.HandleFunc("GET "+prefix+"state", func(w http.ResponseWriter, r *http.Request) { // L400
		a.Lock()         // L401
		defer a.Unlock() // L402
		w.Header().Set("Content-Type", "application/json") // L403
		json.NewEncoder(w).Encode(a.state())               // L404
	})

	// GET live: func3 (SSE stream, keepalive every 5s)
	mux.HandleFunc("GET "+prefix+"live", func(w http.ResponseWriter, r *http.Request) { // L407
		w.Header().Set("Content-Type", "text/event-stream") // L408
		w.WriteHeader(200)                                  // L409
		fl, _ := w.(http.Flusher)                           // L410
		a.live.Add(1)                                       // L411
		defer func() { // L412 func3.1
			a.lastOff.Store(time.Now().Unix()) // ??? time of last disconnect (lastOff at app+0xe8)
			a.live.Add(-1)                     // L412
		}()
		ticker := time.NewTicker(5 * time.Second) // L413 (0x12a05f200 ns)
		defer ticker.Stop()                       // L414 (deferwrap1)
		for {                                     // L415
			if _, err := io.WriteString(w, ": hi\n\n"); err != nil { // L416-417
				return
			}
			if fl != nil { // L419
				fl.Flush() // L420
			}
			select { // L422-425
			case <-ticker.C: // index 0: keepalive again
			case <-r.Context().Done(): // index 1: client gone
				return
			}
		}
	})

	// GET hundreds aim trainer.txt: func4 (download generated Workshop script)
	mux.HandleFunc("GET "+prefix+"hundreds aim trainer.txt", func(w http.ResponseWriter, r *http.Request) { // L429
		a.Lock()                      // L430
		text := a.make(a.Items)       // L431 ??? make(items []item) string
		prob := a.problem()           // L432 ??? problem() string
		a.Unlock()                    // L433
		if prob != "" {               // L434
			http.Error(w, prob, 400) // L435
			return                   // L436
		}
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")                                // L438
		w.Header().Set("Content-Disposition", `attachment; filename="hundreds aim trainer.txt"`) // L439
		io.WriteString(w, text)                                                                   // L440
	})

	// POST add: func7 via postJSON
	mux.HandleFunc("POST "+prefix+"add", postJSON("add", func7)) // L443 (rodata "addtc", len 3)

	// POST upload: func8 via postJSON
	mux.HandleFunc("POST "+prefix+"upload", postJSON("upload", func8)) // L443 (rodata "uploa", len 6)

	// POST settings: serve_func9  (L480 closure, L443 wrapper)
	mux.HandleFunc("POST "+prefix+"settings", postJSON("settings", serve_func9)) // L443 (rodata "setti", len 8)

	// POST remove: serve_func10 (closure over func6 + a)   (L486)
	mux.HandleFunc("POST "+prefix+"remove", postJSON("remove", serve_func10)) // L443 (rodata "remov", len 6)

	// POST move: serve_func11 (L492)
	mux.HandleFunc("POST "+prefix+"move", postJSON("move", serve_func11)) // L443 (rodata "movet", len 4)

	// POST rename: serve_func12 (L500)
	mux.HandleFunc("POST "+prefix+"rename", postJSON("rename", serve_func12)) // L443 (rodata "renam", len 6)

	// POST tick: serve_func13 (L507)
	mux.HandleFunc("POST "+prefix+"tick", postJSON("tick", serve_func13)) // L443 (rodata "tickc", len 4)

	// POST tickall: serve_func14 (L528)
	mux.HandleFunc("POST "+prefix+"tickall", postJSON("tickall", serve_func14)) // L443 (rodata "ticka", len 7)

	// POST game: serve_func15 (L550)
	mux.HandleFunc("POST "+prefix+"game", postJSON("game", serve_func15)) // L443 (rodata "gameb", len 4)

	// POST browse: serve_func16 is a direct http handler (no postJSON wrapper)   (L561)
	mux.HandleFunc("POST "+prefix+"browse", serve_func16) // L561

	// POST folder: serve_func17 (L570)
	mux.HandleFunc("POST "+prefix+"folder", postJSON("folder", serve_func17)) // L443 (rodata "folde", len 6)

	// POST rescan: serve_func18 (L580)
	mux.HandleFunc("POST "+prefix+"rescan", postJSON("rescan", serve_func18)) // L443 (rodata "resca", len 6)

	// POST copy: serve_func19 (L581); name "copy" skips a.save in postJSON
	mux.HandleFunc("POST "+prefix+"copy", postJSON("copy", serve_func19)) // L443 (rodata "copyT", len 4)

	// serve_func20: closure over mux (L591), returned as the handler.
	return serve_func20 // L591 ??? (needs mux in scope; written by other agent)
}
