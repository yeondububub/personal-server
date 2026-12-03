package auth

import (
	"errors"
	"fmt"
	"strings"
)

type qrVersionSpec struct {
	version    int
	totalData  int
	ecPerBlock int
	blocksG1   int
	dataG1     int
	blocksG2   int
	dataG2     int
	align      []int
	verInfo    uint32
}

// ISO/IEC 18004 ECC Level L specifications for versions 1..10.
var qrVersionsL = []qrVersionSpec{
	{1, 19, 7, 1, 19, 0, 0, nil, 0},
	{2, 34, 10, 1, 34, 0, 0, []int{6, 18}, 0},
	{3, 55, 15, 1, 55, 0, 0, []int{6, 22}, 0},
	{4, 80, 20, 1, 80, 0, 0, []int{6, 26}, 0},
	{5, 108, 26, 1, 108, 0, 0, []int{6, 30}, 0},
	{6, 136, 18, 2, 68, 0, 0, []int{6, 34}, 0},
	{7, 156, 20, 2, 78, 0, 0, []int{6, 22, 38}, 0x07C94},
	{8, 194, 24, 2, 97, 0, 0, []int{6, 24, 42}, 0x085BC},
	{9, 232, 30, 2, 116, 0, 0, []int{6, 26, 46}, 0x09A99},
	{10, 274, 18, 2, 68, 2, 69, []int{6, 28, 50}, 0x0A4D3},
}

func GenerateQRSVG(text string) (string, error) {
	grid, err := encodeQRMatrix([]byte(text))
	if err != nil {
		return "", err
	}
	size := len(grid)
	quiet := 4
	total := size + quiet*2

	var path strings.Builder
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			if grid[y][x] {
				fmt.Fprintf(&path, "M%d,%dh1v1h-1z", x+quiet, y+quiet)
			}
		}
	}

	return fmt.Sprintf(
		`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %d %d" shape-rendering="crispEdges"><rect width="%d" height="%d" fill="#ffffff"/><path d="%s" fill="#0f172a"/></svg>`,
		total, total, total, total, path.String(),
	), nil
}

func encodeQRMatrix(data []byte) ([][]bool, error) {
	var spec *qrVersionSpec
	for i := range qrVersionsL {
		v := &qrVersionsL[i]
		countBits := 8
		if v.version >= 10 {
			countBits = 16
		}
		neededBits := 4 + countBits + len(data)*8
		if neededBits <= v.totalData*8 {
			spec = v
			break
		}
	}
	if spec == nil {
		return nil, errors.New("qr payload too long")
	}

	codewords := buildQRCodewords(data, *spec)
	size := spec.version*4 + 17

	base := make([][]bool, size)
	reserved := make([][]bool, size)
	for y := 0; y < size; y++ {
		base[y] = make([]bool, size)
		reserved[y] = make([]bool, size)
	}

	placeFinder(base, reserved, 0, 0)
	placeFinder(base, reserved, size-7, 0)
	placeFinder(base, reserved, 0, size-7)

	for i := 8; i < size-8; i++ {
		dark := i%2 == 0
		base[6][i] = dark
		reserved[6][i] = true
		base[i][6] = dark
		reserved[i][6] = true
	}

	// Dark module
	base[4*spec.version+9][8] = true
	reserved[4*spec.version+9][8] = true

	// Alignment patterns
	for _, cy := range spec.align {
		for _, cx := range spec.align {
			if reserved[cy][cx] {
				continue
			}
			placeAlignment(base, reserved, cx, cy)
		}
	}

	// Reserve format info areas
	for i := 0; i <= 8; i++ {
		reserved[8][i] = true
		reserved[i][8] = true
	}
	for i := 0; i < 8; i++ {
		reserved[8][size-1-i] = true
		reserved[size-1-i][8] = true
	}

	// Place version info for versions >= 7
	if spec.verInfo != 0 {
		for i := 0; i < 18; i++ {
			bit := ((spec.verInfo >> i) & 1) == 1
			r := i / 3
			c := size - 11 + (i % 3)
			base[r][c] = bit
			reserved[r][c] = true
			base[c][r] = bit
			reserved[c][r] = true
		}
	}

	// Place data bits in zigzag
	bitIdx := 0
	totalBits := len(codewords) * 8
	upward := true
	for col := size - 1; col > 0; col -= 2 {
		if col == 6 {
			col--
		}
		for step := 0; step < size; step++ {
			row := step
			if upward {
				row = size - 1 - step
			}
			for dx := 0; dx < 2; dx++ {
				x := col - dx
				if reserved[row][x] {
					continue
				}
				if bitIdx < totalBits {
					b := codewords[bitIdx/8]
					base[row][x] = ((b >> (7 - (bitIdx % 8))) & 1) == 1
					bitIdx++
				}
			}
		}
		upward = !upward
	}

	// Pick best mask 0..7
	bestPenalty := int(^uint(0) >> 1)
	var bestGrid [][]bool
	for mask := 0; mask < 8; mask++ {
		candidate := make([][]bool, size)
		for y := 0; y < size; y++ {
			candidate[y] = make([]bool, size)
			for x := 0; x < size; x++ {
				v := base[y][x]
				if !reserved[y][x] && qrMaskBit(mask, x, y) {
					v = !v
				}
				candidate[y][x] = v
			}
		}
		applyFormatBits(candidate, mask)
		p := qrPenalty(candidate)
		if p < bestPenalty {
			bestPenalty = p
			bestGrid = candidate
		}
	}

	return bestGrid, nil
}

func placeFinder(grid, reserved [][]bool, ox, oy int) {
	size := len(grid)
	for dy := -1; dy <= 7; dy++ {
		y := oy + dy
		if y < 0 || y >= size {
			continue
		}
		for dx := -1; dx <= 7; dx++ {
			x := ox + dx
			if x < 0 || x >= size {
				continue
			}
			reserved[y][x] = true
			if dx >= 0 && dx <= 6 && dy >= 0 && dy <= 6 {
				if dx == 0 || dx == 6 || dy == 0 || dy == 6 || (dx >= 2 && dx <= 4 && dy >= 2 && dy <= 4) {
					grid[y][x] = true
				}
			}
		}
	}
}

func placeAlignment(grid, reserved [][]bool, cx, cy int) {
	for dy := -2; dy <= 2; dy++ {
		for dx := -2; dx <= 2; dx++ {
			y := cy + dy
			x := cx + dx
			reserved[y][x] = true
			dist := dx
			if dist < 0 {
				dist = -dist
			}
			ad := dy
			if ad < 0 {
				ad = -ad
			}
			if ad > dist {
				dist = ad
			}
			grid[y][x] = dist == 0 || dist == 2
		}
	}
}

func qrMaskBit(mask, x, y int) bool {
	switch mask {
	case 0:
		return (x+y)%2 == 0
	case 1:
		return y%2 == 0
	case 2:
		return x%3 == 0
	case 3:
		return (x+y)%3 == 0
	case 4:
		return ((y/2)+(x/3))%2 == 0
	case 5:
		return ((x*y)%2)+((x*y)%3) == 0
	case 6:
		return (((x*y)%2)+((x*y)%3))%2 == 0
	case 7:
		return (((x+y)%2)+((x*y)%3))%2 == 0
	default:
		return false
	}
}

func formatBitsL(mask int) uint16 {
	// ECC Level L = 01
	data := uint16((0b01 << 3) | (mask & 0b111))
	rem := data << 10
	for i := 14; i >= 10; i-- {
		if (rem>>i)&1 != 0 {
			rem ^= 0x537 << (i - 10)
		}
	}
	return ((data << 10) | rem) ^ 0x5412
}

func applyFormatBits(grid [][]bool, mask int) {
	size := len(grid)
	bits := formatBitsL(mask)

	// Bit 0..14 where bit 14 is MSB placed at (8,0) and (size-1,8)
	getBit := func(i int) bool {
		return ((bits >> i) & 1) == 1
	}

	// Around top-left finder
	for i := 0; i <= 5; i++ {
		grid[8][i] = getBit(14 - i)
	}
	grid[8][7] = getBit(8)
	grid[8][8] = getBit(7)
	grid[7][8] = getBit(6)
	for i := 0; i <= 5; i++ {
		grid[5-i][8] = getBit(5 - i)
	}

	// Top-right & bottom-left
	for i := 0; i < 8; i++ {
		grid[8][size-1-i] = getBit(i)
	}
	for i := 0; i < 7; i++ {
		grid[size-1-i][8] = getBit(14 - i)
	}
}

func buildQRCodewords(data []byte, spec qrVersionSpec) []byte {
	var bits []bool
	appendBits := func(val, width int) {
		for i := width - 1; i >= 0; i-- {
			bits = append(bits, ((val>>i)&1) == 1)
		}
	}

	// Byte mode = 0100
	appendBits(0b0100, 4)
	if spec.version >= 10 {
		appendBits(len(data), 16)
	} else {
		appendBits(len(data), 8)
	}
	for _, b := range data {
		appendBits(int(b), 8)
	}

	capBits := spec.totalData * 8
	for i := 0; i < 4 && len(bits) < capBits; i++ {
		bits = append(bits, false)
	}
	for len(bits)%8 != 0 {
		bits = append(bits, false)
	}

	dataBytes := make([]byte, 0, spec.totalData)
	for i := 0; i < len(bits); i += 8 {
		var b byte
		for j := 0; j < 8; j++ {
			b <<= 1
			if bits[i+j] {
				b |= 1
			}
		}
		dataBytes = append(dataBytes, b)
	}

	pad := [2]byte{0xEC, 0x11}
	for i := 0; len(dataBytes) < spec.totalData; i++ {
		dataBytes = append(dataBytes, pad[i%2])
	}

	// Split into blocks and compute RS error correction
	numBlocks := spec.blocksG1 + spec.blocksG2
	dataBlocks := make([][]byte, numBlocks)
	ecBlocks := make([][]byte, numBlocks)
	gen := rsGeneratorPoly(spec.ecPerBlock)

	offset := 0
	maxDataLen := 0
	for i := 0; i < numBlocks; i++ {
		bLen := spec.dataG1
		if i >= spec.blocksG1 {
			bLen = spec.dataG2
		}
		if bLen > maxDataLen {
			maxDataLen = bLen
		}
		blk := dataBytes[offset : offset+bLen]
		offset += bLen
		dataBlocks[i] = blk
		ecBlocks[i] = rsRemainder(blk, gen)
	}

	out := make([]byte, 0, spec.totalData+numBlocks*spec.ecPerBlock)
	for i := 0; i < maxDataLen; i++ {
		for b := 0; b < numBlocks; b++ {
			if i < len(dataBlocks[b]) {
				out = append(out, dataBlocks[b][i])
			}
		}
	}
	for i := 0; i < spec.ecPerBlock; i++ {
		for b := 0; b < numBlocks; b++ {
			out = append(out, ecBlocks[b][i])
		}
	}
	return out
}

func gfMul(a, b byte) byte {
	var res byte
	for b > 0 {
		if b&1 != 0 {
			res ^= a
		}
		hi := a & 0x80
		a <<= 1
		if hi != 0 {
			a ^= 0x1D
		}
		b >>= 1
	}
	return res
}

func rsGeneratorPoly(degree int) []byte {
	poly := []byte{1}
	root := byte(1)
	for i := 0; i < degree; i++ {
		next := make([]byte, len(poly)+1)
		for j := 0; j < len(poly); j++ {
			next[j] ^= poly[j]
			next[j+1] ^= gfMul(poly[j], root)
		}
		poly = next
		root = gfMul(root, 2)
	}
	return poly
}

func rsRemainder(data, gen []byte) []byte {
	ecLen := len(gen) - 1
	rem := make([]byte, ecLen)
	for _, b := range data {
		factor := b ^ rem[0]
		copy(rem, rem[1:])
		rem[ecLen-1] = 0
		for j := 0; j < ecLen; j++ {
			rem[j] ^= gfMul(gen[j+1], factor)
		}
	}
	return rem
}

func qrPenalty(grid [][]bool) int {
	size := len(grid)
	penalty := 0

	// Rule 1: 5+ consecutive same-color modules in rows/cols
	for y := 0; y < size; y++ {
		run := 1
		for x := 1; x < size; x++ {
			if grid[y][x] == grid[y][x-1] {
				run++
				if run == 5 {
					penalty += 3
				} else if run > 5 {
					penalty++
				}
			} else {
				run = 1
			}
		}
	}
	for x := 0; x < size; x++ {
		run := 1
		for y := 1; y < size; y++ {
			if grid[y][x] == grid[y-1][x] {
				run++
				if run == 5 {
					penalty += 3
				} else if run > 5 {
					penalty++
				}
			} else {
				run = 1
			}
		}
	}

	// Rule 2: 2x2 blocks of same color
	for y := 0; y < size-1; y++ {
		for x := 0; x < size-1; x++ {
			c := grid[y][x]
			if c == grid[y][x+1] && c == grid[y+1][x] && c == grid[y+1][x+1] {
				penalty += 3
			}
		}
	}

	// Rule 4: dark/light balance
	dark := 0
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			if grid[y][x] {
				dark++
			}
		}
	}
	pct := dark * 100 / (size * size)
	diff := pct - 50
	if diff < 0 {
		diff = -diff
	}
	penalty += (diff / 5) * 10
	return penalty
}
