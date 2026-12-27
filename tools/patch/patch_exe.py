# Appends a read-only section holding the fixed workshop templates and
# repoints the two go:embed string headers (ptr,len) in .data at them.
import struct, sys
src, out, tmplA, tmplB = sys.argv[1:5]
d = bytearray(open(src, 'rb').read())
A = open(tmplA, 'rb').read()
B = open(tmplB, 'rb').read()
IMAGE_BASE = 0x140000000
pe = struct.unpack_from('<I', d, 0x3c)[0]
nsec = struct.unpack_from('<H', d, pe + 6)[0]
optsz = struct.unpack_from('<H', d, pe + 20)[0]
opt = pe + 24
secalign, filealign = struct.unpack_from('<II', d, opt + 32)
sh = opt + optsz
assert struct.unpack_from('<Q', d, opt + 24)[0] == IMAGE_BASE
assert sh + (nsec + 1) * 40 <= struct.unpack_from('<I', d, opt + 60)[0], 'no header room'
secs = [struct.unpack_from('<8sIIII', d, sh + i * 40) for i in range(nsec)]
last_va = max(va + vsz for _, vsz, va, _, _ in secs)
new_va = (last_va + secalign - 1) // secalign * secalign
raw_ptr = (len(d) + filealign - 1) // filealign * filealign
blob = A + b'\0' * ((-len(A)) % 16) 
offB = len(blob)
blob += B
vsize = len(blob)
rawsize = (vsize + filealign - 1) // filealign * filealign
d += b'\0' * (raw_ptr - len(d))
d += blob + b'\0' * (rawsize - vsize)
hdr = struct.pack('<8sIIIIIIHHI', b'.rdatfix', vsize, new_va, rawsize, raw_ptr, 0, 0, 0, 0, 0x40000040)
d[sh + nsec * 40: sh + nsec * 40 + 40] = hdr
struct.pack_into('<H', d, pe + 6, nsec + 1)
struct.pack_into('<I', d, opt + 56, (new_va + vsize + secalign - 1) // secalign * secalign)  # SizeOfImage
init = struct.unpack_from('<I', d, opt + 8)[0]
struct.pack_into('<I', d, opt + 8, init + rawsize)  # SizeOfInitializedData
# repoint string headers (file offsets of .data globals 0x140754f80 / 0x140754f90)
def va2off(va):
    rva = va - IMAGE_BASE
    for name, vsz, sva, rsz, rptr in secs:
        if sva <= rva < sva + rsz:
            return rptr + rva - sva
    raise ValueError(hex(va))
for gva, base, data in [(0x140754f80, 0, A), (0x140754f90, offB, B)]:
    o = va2off(gva)
    oldp, oldl = struct.unpack_from('<QQ', d, o)
    struct.pack_into('<QQ', d, o, IMAGE_BASE + new_va + base, len(data))
    print(f'g_{gva:x}: {oldp:#x}/{oldl} -> {IMAGE_BASE+new_va+base:#x}/{len(data)}')
# "Space used" meter (build.go:263-280): element counts the app adds for the
# template and for the optional subroutines. Raised by what the template edits add
# (estimated, rounded up), so the meter doesn't let an oversized code through.
CODE = [  # (va, original bytes, new bytes, what)
    (0x1402c7f1e, '4d8d9226310000', '4d8d92' + struct.pack('<I', 12982).hex(), 'template base 12582 -> 12982'),
    (0x1402c7faf, '49bf0000000000f08d40', '49bf' + struct.pack('<d', 1013.0).hex(), 'walkHero 958 -> 1013'),
    (0x1402c7feb, '49bf0000000000206f40', '49bf' + struct.pack('<d', 269.0).hex(), 'flyHero 249 -> 269'),
]
for va, old, new, what in CODE:
    o = va2off(va)
    old_b, new_b = bytes.fromhex(old), bytes.fromhex(new)
    assert len(old_b) == len(new_b), what
    assert d[o:o + len(old_b)] == old_b, f'unexpected bytes for {what}: {d[o:o+len(old_b)].hex()}'
    d[o:o + len(new_b)] = new_b
    print('code:', what)
# PE checksum (optional for exes, but keep it valid)
struct.pack_into('<I', d, opt + 64, 0)
s = 0
for i in range(0, len(d) - (len(d) % 2), 2):
    if i == opt + 64 or i == opt + 66:
        continue
    s += d[i] | (d[i + 1] << 8)
    s = (s & 0xffff) + (s >> 16)
if len(d) % 2:
    s += d[-1]; s = (s & 0xffff) + (s >> 16)
s = (s & 0xffff) + (s >> 16)
struct.pack_into('<I', d, opt + 64, (s & 0xffff) + len(d))
open(out, 'wb').write(d)
print('wrote', out, len(d), 'new section va', hex(new_va), 'raw', hex(raw_ptr))
