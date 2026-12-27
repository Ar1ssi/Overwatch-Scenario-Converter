> Kept for reference: the brief each decompiler agent got. Chunk .asm files were slices of `main_disasm.txt`; `sc_src\importer\...` is `source\...` in this repo.

# Reconstruction brief (shared by all agents)

We are recovering Go source code from a stripped Go 1.27 windows/amd64 executable
(module `importer`, single `package main`, no third-party deps, built with -trimpath).
Original files: build.go, cli.go, convert.go, main.go, room.go, sce.go, settings.go,
tape.go, win_windows.go. The app turns KovaaK's `.sce` scenario files into an
Overwatch Workshop script ("hundred's aim trainer") and serves a local web UI.

You get ONE chunk of annotated disassembly and write Go source for exactly those
functions (or exactly the stated source-line range of one big function).

## Files (paths as they were during the reconstruction run)
- `sc_work\chunks\<YOUR_CHUNK>.asm` – your disassembly (only read this one chunk).
- `sc_src\importer\types.go` – AUTHORITATIVE type declarations recovered from the
  binary's type descriptors (exact field names/order/tags). Use them, never redeclare.
- `sc_work\chunks\alltypes.txt` – method sets per type (e.g. `*main.sect` has
  methods axis, is(string) bool, num, numOr) and closure context structs.
- `sc_work\chunks\globals.txt` – every package-level variable address the code touches,
  which functions use it, and its static initial value if any.
- `sc_work\chunks\funcs.txt` – every main.* function: address, size, file:line.
- Embedded files (go:embed strings): `sc_src\importer\embed\tmpl_754f80.txt`
  (global g_140754f80, the Workshop script template, release), `tmpl_754f90.txt`
  (g_140754f90, same template with debug extras), `ui_754fa0.html` (g_140754fa0, web UI).
  Call these globals `tmpl`, `tmplDebug`, `page` in your code.
- Helper tool for reading raw data (static arrays, jump tables, float tables):
  `tools\godis\godis.exe "scenario converter config" hex <hexaddr> <nbytes>`
  and `... typeat <hexaddr>` to decode a type descriptor. Do NOT run the target exe itself.

## Disassembly format
`  <file>:<line>  <addr>  <Go/Plan9 asm>   ; <annotation>`
- Empty file = the function's own source file; line = original source line. Keep that
  line number: put `// L<line>` comments on statements so the merge can be audited.
- Another file (e.g. `sce.go:81`, `dim.go:42`, `slices.go:362`, `abs.go:14`) = inlined
  code from that file. dim.go:42 = math.Max/Min, abs.go = math.Abs, unsafe.go = float bit
  casts, strings.go/slices.go/etc = std library helpers inlined.
- Annotations: `"text"` = string literal (exact when no `…?`; with `…?` the length is
  the nearby `MOVL $n` immediate – truncate the preview to n bytes). `f64 X` = float64
  constant loaded. `type:T` = type descriptor (arg to runtime.newobject, makeslice,
  makemap, mapaccess*, convT*, assertE2I…). `g_<hex>` = package-level variable.
  `funcval:F` = function value / closure F.

## Go register ABI cheat sheet (amd64)
- Integer/pointer args and results, in order: AX, BX, CX, DI, SI, R8, R9, R10, R11.
  Float args/results: X0..X14. A string takes 2 regs (ptr,len), a slice 3 (ptr,len,cap),
  an interface 2 (type/itab, data). Method receiver is the first argument.
- R14 = current goroutine, X15 = always zero. Prologue `CMPQ SP, 0x10(R14); JBE` and
  the trailing `CALL runtime.morestack_noctxt` are stack growth – ignore.
- Closures: context pointer in DX; captured variables at 8(DX), 0x10(DX), ...
- Ignore: write-barrier code (`runtime.gcWriteBarrier*`, `CMPL $0x0, runtime.writeBarrier`),
  `runtime.panicIndex/panicSlice*` (bounds checks), `runtime.racefuncenter`.
- runtime.concatstring2/3/4 → `a+b+c`; runtime.growslice → `append`;
  runtime.mapaccess1_faststr / mapaccess2_faststr → `m[k]` / `v, ok := m[k]`;
  mapassign_faststr → `m[k] = v`; runtime.makemap* → `make(map…)`; makeslice → `make([]T,n)`;
  runtime.slicebytetostring → `string(b)`; stringtoslicebyte → `[]byte(s)`;
  runtime.convT64/convTstring/convTslice + an array of (type,ptr) pairs → building
  `...any` args for fmt.Sprintf etc.; runtime.deferprocStack/deferreturn → `defer`;
  runtime.newproc → `go f()`; runtime.selectgo → `select`; runtime.chansend1/chanrecv1.
  Map range loops call runtime.mapIterStart/mapIterNext (or maps.Iter…).
- **Operand order (Plan 9):** for everything except CMP the destination is LAST:
  `SUBSD X0, X3` ⇒ X3 = X3 - X0; `MOVSD_XMM 0x10(SP), X1` ⇒ X1 = load.
  `CMPQ a, b` reads naturally: `CMPQ AX, $5; JL x` ⇒ jump if AX < 5 (signed; JB/JA = unsigned).
  `UCOMISD A, B` compares B against A: JA ⇒ B > A, JAE ⇒ B >= A, JB ⇒ B < A,
  JBE ⇒ B <= A (JP / SETNP handles NaN – usually from `==`/`!=` on floats).
- Go compiles `if cond {}` as a jump AROUND the body, so the branch usually tests the
  negated condition.

## What to write
- Write your result to `source\reconstructed\<YOUR_CHUNK>.go`
  as `package main` source with the imports you used. Idiomatic Go, faithful to the
  machine code: same constants, same order of operations, same strings byte-for-byte,
  same control flow. Do not "improve" or simplify behaviour. Exact float constants matter.
- Use the original function names (`main.(*app).scan` → `func (a *app) scan()`).
  Closures (`f.func1`, `f.func2.1`) become function literals inside their parent if your
  chunk has the parent; otherwise write them as separate funcs named e.g.
  `scan_func2` with a comment saying where they belong.
- Package-level variables: name them `g_<hex>` (as in globals.txt) unless the meaning is
  obvious, then use a good name and note the mapping in your final reply. Don't declare
  globals you don't own; just use them (the integrator declares them).
- If your chunk is a LINE RANGE of a big function (C1/C2/C3 = convert, R1/R2 = findRoom):
  the asm is filtered to those lines. The chunk that starts at the function's first line
  writes the signature; others write only the statements for their range, wrapped as
  `// BEGIN <func> L<a>-L<b>` … `// END`, and list at the top (in a comment) the local
  variables used but declared outside the range, with your best guess at their types.
- When unsure, write your best guess and mark it `// ??? <reason>`. Never leave a
  function out.

## Final reply (keep it short – under 40 lines)
1. Signatures of every function you wrote.
2. Globals you used: `g_<hex>` → meaning/type (one line each).
3. Calls to functions outside your chunk with the argument/result types you inferred.
4. Top uncertainties.
