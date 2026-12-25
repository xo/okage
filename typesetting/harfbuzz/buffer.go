package harfbuzz

import (
	"math"
	"slices"

	"github.com/xo/okage/typesetting/font/opentype/tables"
	"github.com/xo/okage/typesetting/language"
)

/* ported from harfbuzz/src/hb-buffer.hh and hb-buffer.h
 * Copyright © 1998-2004  David Turner and Werner Lemberg
 * Copyright © 2004,2007,2009,2010  Red Hat, Inc.
 * Copyright © 2011,2012  Google, Inc.
 * Red Hat Author(s): Owen Taylor, Behdad Esfahbod
 * Google Author(s): Behdad Esfahbod */

const (
	// The following are used internally; not derived from GDEF.
	substituted tables.GlyphProps = 1 << (iota + 4)
	ligated
	multiplied

	preserve = substituted | ligated | multiplied
)

type bufferScratchFlags uint32

const (
	bsfHasFractionSlash bufferScratchFlags = 1 << iota
	bsfHasDefaultIgnorables
	bsfHasSpaceFallback
	bsfHasGPOSAttachment
	bsfHasCGJ
	bsfHasBrokenSyllable
	bsfHasVariationSelectorFallback
	bsfHasContinuations

	bsfDefault bufferScratchFlags = 0x00000000

	// reserved for shapers' internal use.
	bsfShaper0 bufferScratchFlags = 0x01000000
	bsfShaper1 bufferScratchFlags = 0x02000000
	bsfShaper2 bufferScratchFlags = 0x04000000
	bsfShaper3 bufferScratchFlags = 0x08000000
)

// maximum length of additional context added outside
// input text
const contextLength = 5

// okage: maxOpsDefault is HB_BUFFER_MAX_OPS_DEFAULT of HarfBuzz 15.2.0,
// which raised it from 0x1FFFFFFF (D97).
const (
	maxOpsDefault = 0x3FFFFFFF
	maxLenDefault = 0x3FFFFFFF
)

// Buffer is the main structure holding the input text segment and its properties before shaping,
// and output glyphs and their information after shaping.
type Buffer struct {
	// Info is used as internal storage during the shaping,
	// and also exposes the result: the glyph to display
	// and its original Cluster value.
	Info []GlyphInfo

	// Pos gives the position of the glyphs resulting from the shapping
	// It has the same length has `Info`.
	Pos []GlyphPosition

	// Text before / after the main buffer contents, ordered outward !
	// Index 0 is for "pre-Context", 1 for "post-Context".
	context [2][]rune

	// temporary storage, usully used the following way:
	// 	- truncate the slice
	//	- walk through Info and append glyphs to outInfo
	//	- swap back Into and outInfo with 'swapBuffers'
	outInfo []GlyphInfo

	// Props is required to correctly interpret the input runes.
	Props SegmentProperties
	// Glyph that replaces invisible characters in
	// the shaping result. If set to zero (default), the glyph for the
	// U+0020 SPACE character is used. Otherwise, this value is used
	// verbatim.
	Invisible GID

	// Glyph that replaces characters not found in the font during shaping.
	// The not-found glyph defaults to zero, sometimes known as the
	// ".notdef" glyph.
	NotFound                  GID
	notFoundVariationSelector GID

	// Information about how the text in the buffer should be treated.
	Flags ShappingOptions
	// Precise the cluster handling behavior.
	ClusterLevel ClusterLevel

	// some pathological cases can be constructed
	// (for example with GSUB tables), where the size of the buffer
	// grows out of bounds
	// these bounds avoid such cases, which should never happen with
	// decent font files
	maxOps int // maximum operations allowed
	maxLen int // maximum length allowed

	// okage: the state of the buffer of HarfBuzz 15.1.0 that decides when
	// the shaping stops, and what a lookup that stops keeps (D73):
	//   - inError is true when buffer->successful of HarfBuzz is false: the
	//     buffer has no operations left, or it cannot grow. The shaping then
	//     stops, and the output of the lookup that stopped is dropped.
	//   - allocated is the length of the arrays of HarfBuzz. HarfBuzz
	//     compares a length with maxLen only when the arrays must grow.
	//   - separateOutput is false while outInfo shares the array of Info,
	//     as out_info shares info in HarfBuzz until the output is longer
	//     than the input that it consumed. A lookup then writes its output
	//     into Info, and a lookup that stops keeps what it wrote there.
	//   - spareInfo is the array that outInfo takes when it separates, as
	//     out_info takes the array of pos in HarfBuzz.
	inError        bool
	allocated      int
	separateOutput bool
	spareInfo      []GlyphInfo

	serial       uint
	idx          int                // Cursor into `info` and `pos` arrays
	scratchFlags bufferScratchFlags // Have space-fallback, etc.

	haveOutput bool

	planCache map[Face][]*shapePlan

	digest setDigest

	// okage: D72. normalizeContext is the context of otShapeNormalize,
	// kept here so that it is not allocated for each call.
	normalizeContext otNormalizeContext
}

// NewBuffer allocate a storage with default options.
// It should then be populated with `AddRunes` and shapped with `Shape`.
func NewBuffer() *Buffer {
	return &Buffer{
		ClusterLevel:              MonotoneGraphemes,
		maxOps:                    maxOpsDefault,
		maxLen:                    maxLenDefault,
		planCache:                 map[Face][]*shapePlan{},
		notFoundVariationSelector: 0xFFFFFFFF,
	}
}

// AddRune appends a character with the Unicode value of `codepoint` to `b`, and
// gives it the initial cluster value of `cluster`. Clusters can be any thing
// the client wants, they are usually used to refer to the index of the
// character in the input text stream and are output in the
// `GlyphInfo.Cluster` field.
// This also clears the posterior context (see `AddRunes`).
func (b *Buffer) AddRune(codepoint rune, cluster int) {
	b.append(codepoint, cluster)
	b.clearContext(1)
}

func (b *Buffer) append(codepoint rune, cluster int) {
	// okage: the arrays grow as in hb_buffer_t::add of HarfBuzz 15.1.0
	// (D73).
	if !b.ensure(len(b.Info) + 1) {
		return
	}
	b.Info = append(b.Info, GlyphInfo{codepoint: codepoint, Cluster: cluster})
	b.Pos = append(b.Pos, GlyphPosition{})
}

// AddRunes appends characters from `text` array to `b`. `itemOffset` is the
// position of the first character from `text` that will be appended, and
// `itemLength` is the number of character to add (-1 means the end of the slice).
// When shaping part of a larger text (e.g. a run of text from a paragraph),
// instead of passing just the substring
// corresponding to the run, it is preferable to pass the whole
// paragraph and specify the run start and length as `itemOffset` and
// `itemLength`, respectively, to give HarfBuzz the full context to be able,
// for example, to do cross-run Arabic shaping or properly handle combining
// marks at start of run.
// The cluster value attributed to each rune is the index in the `text` slice.
func (b *Buffer) AddRunes(text []rune, itemOffset, itemLength int) {
	if itemLength < 0 {
		itemLength = len(text) - itemOffset
	}
	// okage: the arrays grow as in hb_buffer_add_codepoints of HarfBuzz
	// 15.1.0, which takes the room for the whole item first (D73).
	if itemLength > math.MaxInt32/8 || !b.ensure(len(b.Info)+itemLength) {
		return
	}

	/* If buffer is empty and pre-context provided, install it.
	* This check is written this way, to make sure people can
	* provide pre-context in one add_utf() call, then provide
	* text in a follow-up call.  See:
	*
	* https://bugzilla.mozilla.org/show_bug.cgi?id=801410#c13 */
	if len(b.Info) == 0 && itemOffset > 0 {
		// add pre-context
		b.clearContext(0)
		for prev := itemOffset - 1; prev >= 0 && len(b.context[0]) < contextLength; prev-- {
			b.context[0] = append(b.context[0], text[prev])
		}
	}

	// okage: D92. The slices grow once for the whole item, and the loop
	// fills the new glyphs in place. append for each rune took 3% to 5% of
	// the time of a long text.
	n, m := len(b.Info), len(b.Pos)
	b.Info = slices.Grow(b.Info, itemLength)[:n+itemLength]
	b.Pos = slices.Grow(b.Pos, itemLength)[:m+itemLength]
	clear(b.Pos[m:])
	info := b.Info[n:]
	for i, u := range text[itemOffset : itemOffset+itemLength] {
		info[i] = GlyphInfo{codepoint: u, Cluster: itemOffset + i}
	}

	// add post-context
	s := min(itemOffset+itemLength+contextLength, len(text))
	b.context[1] = text[itemOffset+itemLength : s]
}

// GuessSegmentProperties fills unset buffer segment properties based on buffer Unicode
// contents and can be used when no other information is available.
//
// If buffer `Props.Script` is zero, it
// will be set to the Unicode script of the first character in
// the buffer that has a script other than Common,
// Inherited, and Unknown.
//
// Next, if buffer `Props.Direction` is zero,
// it will be set to the natural horizontal direction of the
// buffer script, defaulting to `LeftToRight`.
//
// Finally, if buffer Props.Language is empty,
// it will be set to the process's default language.
func (b *Buffer) GuessSegmentProperties() {
	/* If script is not set, guess from buffer contents */
	if b.Props.Script == 0 {
		for _, info := range b.Info {
			script := language.LookupScript(info.codepoint)
			if script.Strong() && script != language.Unknown {
				b.Props.Script = script
				break
			}
		}
	}

	/* If direction is unset, guess from script */
	if b.Props.Direction == 0 {
		b.Props.Direction = getHorizontalDirection(b.Props.Script)
		if b.Props.Direction == 0 {
			b.Props.Direction = LeftToRight
		}
	}

	/* If language is not set, use default language from locale */
	if b.Props.Language == "" {
		b.Props.Language = language.DefaultLanguage()
	}
}

// Clear resets `b` to its initial empty state (including user settings).
// This method should be used to reuse the allocated memory.
func (b *Buffer) Clear() {
	b.ClusterLevel = 0
	b.Flags = 0
	b.Invisible = 0
	b.NotFound = 0
	b.notFoundVariationSelector = 0xFFFFFFFF

	b.Props = SegmentProperties{}
	b.scratchFlags = 0

	b.haveOutput = false
	b.inError = false

	b.idx = 0
	b.Info = b.Info[:0]
	b.outInfo = b.Info
	b.separateOutput = false
	b.Pos = b.Pos[:0]
	b.clearContext(0)
	b.clearContext(1)

	b.serial = 0
}

// okage: ensure, enlarge and makeRoomFor follow hb_buffer_t of HarfBuzz
// 15.1.0, with a count of the length of its arrays in place of the arrays
// (D73). The slices of Go grow by themselves.

// ensure makes sure that the arrays of HarfBuzz have room for size glyphs.
func (b *Buffer) ensure(size int) bool {
	return size == 0 || size < b.allocated || b.enlarge(size)
}

// enlarge grows the arrays as HarfBuzz does. A buffer that must grow past
// maxLen is in error, and an error stops the growth.
func (b *Buffer) enlarge(size int) bool {
	// HarfBuzz computes the size of the arrays in bytes as an unsigned
	// integer of 32 bits, and a glyph takes 20 bytes.
	const maxGlyphs = (1<<32 - 1) / 20
	if size > b.maxLen {
		b.inError = true
		return false
	}
	if b.inError {
		return false
	}
	if size > maxGlyphs {
		b.inError = true
		return false
	}
	n := b.allocated
	for size >= n {
		n += n>>1 + 32
	}
	if n > maxGlyphs {
		b.inError = true
		return false
	}
	b.allocated = n
	return true
}

// makeRoomFor makes room for numOut glyphs in the output, for numIn glyphs
// of the input. The output then takes an array of its own if it would
// write over input that it did not consume.
func (b *Buffer) makeRoomFor(numIn, numOut int) bool {
	if !b.ensure(len(b.outInfo) + numOut) {
		return false
	}
	if !b.separateOutput && len(b.outInfo)+numOut > b.idx+numIn {
		b.spareInfo = append(b.spareInfo[:0], b.outInfo...)
		b.outInfo = b.spareInfo
		b.separateOutput = true
	}
	return true
}

// cur returns the glyph at the cursor, optionaly shifted by `i`.
// Its simply a syntactic sugar for `&b.Info[b.idx+i] `
func (b *Buffer) cur(i int) *GlyphInfo { return &b.Info[b.idx+i] }

// cur returns the position at the cursor, optionaly shifted by `i`.
// Its simply a syntactic sugar for `&b.Pos[b.idx+i]
func (b *Buffer) curPos(i int) *GlyphPosition { return &b.Pos[b.idx+i] }

// returns the last glyph of `outInfo`, or its first slot when it is empty,
// as HarfBuzz does
func (b *Buffer) prev() *GlyphInfo {
	if n := len(b.outInfo); n != 0 {
		return &b.outInfo[n-1]
	}
	return &b.outInfo[:1][0]
}

func (b *Buffer) updateDigest() {
	b.digest = setDigest{}
	for _, glyph := range b.Info {
		b.digest.add(gID(glyph.Glyph))
	}
}

// func (b Buffer) has_separate_output() bool { return info != b.outInfo }

func (b *Buffer) backtrackLen() int {
	if b.haveOutput {
		return len(b.outInfo)
	}
	return b.idx
}

func (b *Buffer) lookaheadLen() int { return len(b.Info) - b.idx }

// func (b *Buffer) nextSerial() uint {
// 	out := b.serial
// 	b.serial++
// 	return out
// }

// Copies glyph at `idx` to `outInfo` before replacing its codepoint by `u`
// Advances `idx`
//
// okage: the methods that write the output return false, and write
// nothing, when the arrays cannot grow, as in HarfBuzz 15.1.0 (D73).
func (b *Buffer) replaceGlyph(u rune) bool {
	return b.replaceGlyphs(1, []rune{u}, nil)
}

// Copies glyph at `idx` to `outInfo` before replacing its glyph by `g`
// Advances `idx`
func (b *Buffer) replaceGlyphIndex(g GID) bool {
	if !b.makeRoomFor(1, 1) {
		return false
	}
	info := b.Info[b.idx]
	info.Glyph = g
	b.outInfo = append(b.outInfo, info)
	b.idx++
	return true
}

// Merges clusters in [idx:idx+numIn], then duplicate `Info[idx]` len(codepoints) times to `outInfo`.
// Advances `idx` by `numIn`. Assume that idx + numIn <= len(Info)
// Also replaces their codepoint by `codepoints` and their glyph by `glyphs` if non nil
func (b *Buffer) replaceGlyphs(numIn int, codepoints []rune, glyphs []GID) bool {
	numOut := max(len(codepoints), len(glyphs))
	if !b.makeRoomFor(numIn, numOut) {
		return false
	}

	b.mergeClusters(b.idx, b.idx+numIn)

	var origInfo GlyphInfo
	if b.idx < len(b.Info) {
		origInfo = *b.cur(0)
	} else {
		origInfo = *b.prev()
	}
	for i := 0; i < numOut; i++ {
		info := origInfo
		if codepoints != nil {
			info.codepoint = codepoints[i]
		}
		if glyphs != nil {
			info.Glyph = glyphs[i]
		}
		b.outInfo = append(b.outInfo, info)
	}

	b.idx += numIn
	return true
}

// makes a copy of the glyph at idx to output and replace in output `codepoint`
// by `r`. Does NOT adavance `idx`
func (b *Buffer) outputRune(r rune) bool {
	return b.replaceGlyphs(0, []rune{r}, nil)
}

// same as outputRune
func (b *Buffer) outputGlyphIndex(g GID) bool {
	return b.replaceGlyphs(0, nil, []GID{g})
}

// outputInfo appends info to the output, without a move of idx.
func (b *Buffer) outputInfo(info GlyphInfo) bool {
	if !b.makeRoomFor(0, 1) {
		return false
	}
	b.outInfo = append(b.outInfo, info)
	return true
}

// Copies glyph at idx to output but doesn't advance idx
func (b *Buffer) copyGlyph() bool {
	return b.outputInfo(b.Info[b.idx])
}

// Copies glyph at `idx` to `outInfo` and advance `idx`.
// If there's no output, just advance `idx`.
func (b *Buffer) nextGlyph() bool {
	if b.haveOutput {
		return b.outputNext(1)
	}
	b.idx++
	return true
}

// Copies `n` glyphs from `idx` to `outInfo` and advances `idx`.
// If there's no output, just advance idx.
func (b *Buffer) nextGlyphs(n int) bool {
	if b.haveOutput {
		return b.outputNext(n)
	}
	b.idx += n
	return true
}

// outputNext copies n glyphs from idx to the output, and advances idx.
// While the output is the input up to idx, in the same array, it only
// grows the output.
func (b *Buffer) outputNext(n int) bool {
	if !b.separateOutput && len(b.outInfo) == b.idx {
		b.outInfo = b.outInfo[:b.idx+n]
	} else {
		if !b.ensure(len(b.outInfo) + n) {
			return false
		}
		b.outInfo = append(b.outInfo, b.Info[b.idx:b.idx+n]...)
	}
	b.idx += n
	return true
}

// skipGlyph advances idx without copying to output
func (b *Buffer) skipGlyph() { b.idx++ }

// Adds glyph flags in mask to infos with clusters between start and end.
// The start index will be from out-buffer if [fromOutBuffer] is true.
// If [interior] is true, then the cluster having the minimum value is skipped.
func (b *Buffer) setGlyphFlags(mask GlyphMask, start, end int, interior, fromOutBuffer bool) {
	// okage: HarfBuzz computes end - start without a sign, so it also
	// returns when end is before start. This happens when start is in the
	// output buffer and the output buffer is longer than idx. go-text then
	// set the flags and took the operations for them (D73).
	if end != maxInt && uint(end-start) > 255 {
		return
	}

	info := b.Info
	end = min(end, len(info))

	if interior && !fromOutBuffer && end-start < 2 {
		return
	}

	if !fromOutBuffer || !b.haveOutput {
		if !interior {
			for i := start; i < end; i++ {
				info[i].Mask |= mask
			}
		} else {
			cluster := b.findMinCluster(info, start, end, maxInt)
			b.infosSetGlyphFlags(info, start, end, cluster, mask)
		}
	} else {
		// assert (start <= out_len);
		// assert (idx <= end);
		outInfo := b.outInfo
		if !interior {
			for i := start; i < len(outInfo); i++ {
				outInfo[i].Mask |= mask
			}
			for i := b.idx; i < end; i++ {
				info[i].Mask |= mask
			}
		} else {
			cluster := b.findMinCluster(info, b.idx, end, maxInt)
			cluster = b.findMinCluster(outInfo, start, len(outInfo), cluster)

			b.infosSetGlyphFlags(outInfo, start, len(outInfo), cluster, mask)
			b.infosSetGlyphFlags(info, b.idx, end, cluster, mask)
		}
	}
}

// spendOps takes n operations, and puts the buffer in error when it has no
// operations left, as HarfBuzz 15.1.0 does (D73).
func (b *Buffer) spendOps(n int) bool {
	b.maxOps -= n
	if b.maxOps < 0 {
		b.inError = true
		return false
	}
	return true
}

func (b *Buffer) setMasks(value, mask GlyphMask, clusterStart, clusterEnd int) {
	if mask == 0 {
		return
	}
	notMask := ^mask
	value &= mask

	b.spendOps(len(b.Info))

	for i, info := range b.Info {
		if clusterStart <= info.Cluster && info.Cluster < clusterEnd {
			b.Info[i].Mask = (info.Mask & notMask) | value
		}
	}
}

// performs the merge without checks
func (b *Buffer) mergeClustersImpl(start, end int) {
	cluster := b.Info[start].Cluster

	for i := start + 1; i < end; i++ {
		cluster = min(cluster, b.Info[i].Cluster)
	}

	// okage: the operations include the glyphs of the extension, and the
	// extension stops when the buffer is in error, as in HarfBuzz 15.1.0.
	// go-text took only end - start (D73).
	if !b.inError {
		// Extend end
		if cluster != b.Info[end-1].Cluster {
			for end < len(b.Info) && b.Info[end-1].Cluster == b.Info[end].Cluster {
				end++
			}
		}

		// Extend start
		if cluster != b.Info[start].Cluster {
			for b.idx < start && b.Info[start-1].Cluster == b.Info[start].Cluster {
				start--
			}
		}

		// If we hit the start of buffer, continue in out-buffer.
		if b.idx == start && b.Info[start].Cluster != cluster {
			startC := b.Info[start].Cluster
			i := len(b.outInfo)
			for ; i != 0 && b.outInfo[i-1].Cluster == startC; i-- {
				b.outInfo[i-1].setCluster(cluster, 0)
			}
			b.maxOps -= len(b.outInfo) - i
		}
	}

	b.spendOps(end - start)

	for i := start; i < end; i++ {
		b.Info[i].setCluster(cluster, 0)
	}
}

func (b *Buffer) mergeClusters(start, end int) {
	if end-start < 2 {
		return
	}
	if !b.ClusterLevel.isMonotone() {
		b.unsafeToBreak(start, end)
		return
	}
	b.mergeClustersImpl(start, end)
}

func (b *Buffer) mergeGraphemeClusters(start, end int) {
	if end-start < 2 {
		return
	}
	if !b.ClusterLevel.isGraphemes() {
		b.unsafeToBreak(start, end)
		return
	}
	b.mergeClustersImpl(start, end)
}

// merge clusters for deleting current glyph, and skip it.
func (b *Buffer) deleteGlyph() {
	// The logic here is duplicated in hb_ot_hide_default_ignorables().

	cluster := b.Info[b.idx].Cluster
	if L := len(b.outInfo); b.idx+1 < len(b.Info) && cluster == b.Info[b.idx+1].Cluster ||
		L != 0 && cluster == b.outInfo[L-1].Cluster {
		/* Cluster survives; do nothing. */
		goto done
	}

	if L := len(b.outInfo); L != 0 {
		/* Merge cluster backward. */
		// okage: the merge takes operations, and does not happen when the
		// buffer is in error, as in HarfBuzz 15.1.0 (D73).
		if cluster < b.outInfo[L-1].Cluster && !b.inError {
			mask := b.Info[b.idx].Mask
			oldCluster := b.outInfo[L-1].Cluster
			i := L
			for ; i != 0 && b.outInfo[i-1].Cluster == oldCluster; i-- {
				b.outInfo[i-1].setCluster(cluster, mask)
			}
			b.spendOps(L - i)
		}
		goto done
	}

	if b.idx+1 < len(b.Info) {
		/* Merge cluster forward. */
		b.mergeClusters(b.idx, b.idx+2)
		goto done
	}

done:
	b.skipGlyph()
}

func (b *Buffer) deleteGlyphsInplace(filter func(*GlyphInfo) bool) {
	// Merge clusters and delete filtered glyphs.
	// NOTE! We can't use out-buffer as we have positioning data.

	// Before positioning (as for the glyphs deleted by an AAT morx table),
	// the positions can be fewer than the glyphs, as after glyphs were
	// inserted, unlike in C, where they share their allocation.
	if n := len(b.Info) - len(b.Pos); n > 0 {
		b.Pos = append(b.Pos, make([]GlyphPosition, n)...)
	}
	var (
		j    int
		info = b.Info
		pos  = b.Pos
	)
	for i := range info {
		if filter(&info[i]) {
			/* Merge clusters.
			* Same logic as buffer.deleteGlyph(), but for in-place removal. */

			cluster := info[i].Cluster
			if i+1 < len(b.Info) && cluster == info[i+1].Cluster {
				// Cluster survives; do nothing.
				continue
			}

			if j != 0 {
				// Merge cluster backward.
				// okage: the merge takes operations, as in HarfBuzz
				// 15.1.0 (D73).
				if cluster < info[j-1].Cluster && !b.inError {
					mask := info[i].Mask
					oldCluster := info[j-1].Cluster
					k := j
					for ; k != 0 && info[k-1].Cluster == oldCluster; k-- {
						info[k-1].setCluster(cluster, mask)
					}
					b.spendOps(j - k)
				}
				continue
			}

			if i+1 < len(b.Info) {
				// Merge cluster forward.
				b.mergeClusters(i, i+2)
			}

			continue
		}

		if j != i {
			info[j] = info[i]
			pos[j] = pos[i]
		}
		j++
	}
	b.Info = b.Info[:j]
	b.Pos = b.Pos[:j]
}

// unsafeToBreak adds the flag `GlyphFlagUnsafeToBreak`
// when needed, between `start` and `end`.
func (b *Buffer) unsafeToBreak(start, end int) {
	b.setGlyphFlags(GlyphUnsafeToBreak|GlyphUnsafeToConcat, start, end, true, false)
}

func (b *Buffer) safeToInsertTatweel(start, end int) {
	if (b.Flags & ProduceSafeToInsertTatweel) == 0 {
		b.unsafeToBreak(start, end)
		return
	}
	b.setGlyphFlags(GlyphSafeToInsertTatweel, start, end, true, false)
}

// start = 0, end = maxInt
func (b *Buffer) unsafeToConcat(start, end int) {
	if (b.Flags & ProduceUnsafeToConcat) == 0 {
		return
	}
	b.setGlyphFlags(GlyphUnsafeToConcat, start, end, false, false)
}

func (b *Buffer) unsafeToBreakFromOutbuffer(start, end int) {
	b.setGlyphFlags(GlyphUnsafeToBreak|GlyphUnsafeToConcat, start, end, true, true)
}

// unsafeToBreakInOutbuffer marks the glyphs of the output from start to
// end unsafe to break and unsafe to concat. Both ends are indexes in the
// output.
//
// okage: this is unsafe_to_break_in_outbuffer of HarfBuzz 15.2.0 (D97).
func (b *Buffer) unsafeToBreakInOutbuffer(start, end int) {
	if end-start < 2 {
		return
	}
	cluster := b.findMinCluster(b.outInfo, start, end, maxInt)
	b.infosSetGlyphFlags(b.outInfo, start, end, cluster, GlyphUnsafeToBreak|GlyphUnsafeToConcat)
}

func (b *Buffer) unsafeToConcatFromOutbuffer(start, end int) {
	if (b.Flags & ProduceUnsafeToConcat) == 0 {
		return
	}
	b.setGlyphFlags(GlyphUnsafeToConcat, start, end, false, true)
}

// return the smallest cluster between `cluster` and  infos[start:end]
func (b *Buffer) findMinCluster(infos []GlyphInfo, start, end, cluster int) int {
	if start == end {
		return cluster
	}
	if b.ClusterLevel == Characters {
		for i := start; i < end; i++ {
			cluster = min(cluster, infos[i].Cluster)
		}
		return cluster
	}
	return min(cluster, min(infos[start].Cluster, infos[end-1].Cluster))
}

func (b *Buffer) infosSetGlyphFlags(infos []GlyphInfo, start, end, cluster int, mask GlyphMask) {
	if start == end {
		return
	}

	b.spendOps(end - start)

	clusterFirst := infos[start].Cluster
	clusterLast := infos[end-1].Cluster

	if b.ClusterLevel == Characters || (cluster != clusterFirst && cluster != clusterLast) {
		for i := start; i < end; i++ {
			if cluster != infos[i].Cluster {
				infos[i].Mask |= mask
			}
		}
		return
	}

	/* Monotone clusters */

	if cluster == clusterFirst {
		for i := end; start < i && infos[i-1].Cluster != clusterFirst; i-- {
			infos[i-1].Mask |= mask
		}
	} else /* cluster == clusterLast */ {
		for i := start; i < end && infos[i].Cluster != clusterLast; i++ {
			infos[i].Mask |= mask
		}
	}
}

// reset `b.outInfo`, and adjust `pos` to have
// same length as `Info` (without zeroing its values)
func (b *Buffer) clearPositions() {
	b.haveOutput = false
	// b.have_positions = true

	b.outInfo = b.Info[:0]
	b.separateOutput = false

	L := len(b.Info)
	if cap(b.Pos) >= L {
		b.Pos = b.Pos[:L]
	} else {
		b.Pos = make([]GlyphPosition, L)
	}
}

// truncate `outInfo` and set `haveOutput` to true. The output shares the
// array of Info until it separates.
func (b *Buffer) clearOutput() {
	b.haveOutput = true
	// b.have_positions = false

	b.outInfo = b.Info[:0]
	b.separateOutput = false
	b.idx = 0
}

func (b *Buffer) clearContext(side uint) { b.context[side] = b.context[side][:0] }

// reverses the subslice [start:end] of the buffer contents
func (b *Buffer) reverseRange(start, end int) {
	if end-start < 2 {
		return
	}
	info := b.Info[start:end]
	// okage: D123. The substitution can add glyphs, and Pos gets their number
	// only after it. Before that the positions hold nothing, and HarfBuzz
	// tests have_positions here. go-text panics for a dotted circle that the
	// Indic shaper adds before two left matras.
	if end > len(b.Pos) {
		slices.Reverse(info)
		return
	}
	pos := b.Pos[start:end]
	L := len(info)
	_ = pos[L-1] // BCE
	for i := L/2 - 1; i >= 0; i-- {
		opp := L - 1 - i
		info[i], info[opp] = info[opp], info[i]
		pos[i], pos[opp] = pos[opp], pos[i] // same length
	}
}

// Reverse reverses buffer contents, that is the order of the `Info` and `Pos` slices.
func (b *Buffer) Reverse() { b.reverseRange(0, len(b.Info)) }

func (b *Buffer) reverseClusters() {
	b.reverseGroups(func(gi1, gi2 *GlyphInfo) bool {
		return gi1.Cluster == gi2.Cluster
	}, false)
}

// mergeClusters = false
func (b *Buffer) reverseGroups(groupFunc func(*GlyphInfo, *GlyphInfo) bool, mergeClusters bool) {
	if len(b.Info) == 0 {
		return
	}

	count := len(b.Info)
	start := 0
	var i int
	for i = 1; i < count; i++ {
		if !groupFunc(&b.Info[i-1], &b.Info[i]) {
			if mergeClusters {
				b.mergeClusters(start, i)
			}
			b.reverseRange(start, i)
			start = i
		}
	}

	if mergeClusters {
		b.mergeClusters(start, i)
	}
	b.reverseRange(start, i)

	b.Reverse()
}

// swap back the temporary outInfo buffer to `Info`
// and resets the cursor `idx`.
// Assume that haveOutput is true, and toogle it.
//
// okage: this is hb_buffer_t::sync of HarfBuzz 15.1.0. When the buffer is
// in error, it drops the output and keeps Info, with the output that was
// written into its array before the output separated (D73).
func (b *Buffer) swapBuffers() bool {
	ret := false
	if !b.inError && b.nextGlyphs(len(b.Info)-b.idx) {
		if b.separateOutput {
			b.Info, b.spareInfo = b.outInfo, b.Info
		} else {
			b.Info = b.Info[:len(b.outInfo)]
		}
		ret = true
	}
	b.haveOutput = false
	b.outInfo = b.Info[:0]
	b.separateOutput = false
	b.idx = 0
	return ret
}

// returns an unique id
func (b *Buffer) allocateLigID() uint8 {
	ligID := uint8(b.serial & 0x07)
	b.serial++
	if ligID == 0 { // in case of overflow
		ligID = b.allocateLigID()
	}
	return ligID
}

// return false if maximum ops limit is reached
//
// okage: the checks follow hb_buffer_t::shift_forward of HarfBuzz 15.1.0,
// and the glyphs that the shift exposes after the end are zero (D73).
func (b *Buffer) shiftForward(count int) bool {
	//   assert (have_output);
	L := len(b.Info)
	if !b.ensure(L + count) {
		return false
	}
	if !b.spendOps(L - b.idx) {
		return false
	}
	b.Info = slices.Grow(b.Info, count)[:L+count]
	if !b.separateOutput {
		b.outInfo = b.Info[:len(b.outInfo)]
	}
	copy(b.Info[b.idx+count:], b.Info[b.idx:L])
	if b.idx+count > L {
		clear(b.Info[L : b.idx+count])
	}
	b.idx += count
	return true
}

// okage: the checks follow hb_buffer_t::move_to of HarfBuzz 15.1.0 (D73).
func (b *Buffer) moveTo(i int) bool {
	if !b.haveOutput {
		// assert(i <= len)
		b.idx = i
		return true
	}
	if b.inError {
		return false
	}

	// assert(i <= out_len+(len-idx))
	outL := len(b.outInfo)
	if outL < i {
		count := i - outL
		if !b.makeRoomFor(count, count) {
			return false
		}
		if !b.spendOps(count) {
			return false
		}

		b.outInfo = append(b.outInfo, b.Info[b.idx:count+b.idx]...)
		b.idx += count
	} else if outL > i {
		/* Tricky part: rewinding... */
		count := outL - i

		if b.idx < count && !b.shiftForward(count-b.idx) {
			return false
		}

		// assert(idx >= count)

		if !b.spendOps(count) {
			return false
		}

		b.idx -= count
		copy(b.Info[b.idx:], b.outInfo[outL-count:outL])
		b.outInfo = b.outInfo[:outL-count]
	}
	return true
}

func (b *Buffer) collectGlyphs(out *intSet) {
	out.Clear()
	for _, info := range b.Info {
		out.addGlyph(info.Glyph)
	}
}

// iterator over the grapheme of a buffer
type graphemesIterator struct {
	buffer *Buffer
	start  int
}

// at the end of the buffer, start >= len(info)
func (g *graphemesIterator) next() (start, end int) {
	info := g.buffer.Info
	count := len(info)
	start = g.start
	if start >= count {
		return
	}
	for end = g.start + 1; end < count && info[end].isContinuation(); end++ {
	}
	g.start = end
	return start, end
}

func (b *Buffer) graphemesIterator() (*graphemesIterator, int) {
	return &graphemesIterator{buffer: b}, len(b.Info)
}

// iterator over clusters of a buffer with the loop
// for start, end := iter.Next(); start < count; start, end = iter.Next() {}
type clusterIterator struct {
	buffer *Buffer
	start  int
}

// returns the next cluster delimited by [start, end[
func (c *clusterIterator) next() (start, end int) {
	info := c.buffer.Info
	count := len(info)
	start = c.start
	if start >= count {
		return
	}
	cluster := info[start].Cluster
	for end = start + 1; end < count && cluster == info[end].Cluster; end++ {
	}
	c.start = end

	return start, end
}

func (b *Buffer) clusterIterator() (*clusterIterator, int) {
	return &clusterIterator{buffer: b}, len(b.Info)
}

// iterator over syllables of a buffer
type syllableIterator struct {
	buffer *Buffer
	start  int
}

const maxSyllableLength = 64

func (c *syllableIterator) next() (start, end int) {
	info := c.buffer.Info
	start = c.start
	count := start + min(len(info)-start, maxSyllableLength)
	if start >= count {
		return
	}
	syllable := info[start].syllable
	for end = start + 1; end < count && syllable == info[end].syllable; end++ {
	}
	c.start = end
	return start, end
}

func (b *Buffer) syllableIterator() (*syllableIterator, int) {
	return &syllableIterator{buffer: b}, len(b.Info)
}

// only modifies Info, thus assume Pos is not used yet
func (b *Buffer) sort(start, end int, compar func(a, b *GlyphInfo) int) {
	for i := start + 1; i < end; i++ {
		j := i
		for j > start && compar(&b.Info[j-1], &b.Info[i]) > 0 {
			j--
		}
		if i == j {
			continue
		}
		// move item i to occupy place for item j, shift what's in between.
		b.mergeClusters(j, i+1)

		t := b.Info[i]
		copy(b.Info[j+1:], b.Info[j:i])
		b.Info[j] = t
	}
}

func (b *Buffer) mergeOutClustersImpl(start, end int) {
	cluster := b.outInfo[start].Cluster

	for i := start + 1; i < end; i++ {
		cluster = min(cluster, b.outInfo[i].Cluster)
	}

	// okage: the merge takes operations, and the extension stops when the
	// buffer is in error, as in HarfBuzz 15.1.0. HarfBuzz also
	// extends only when the cluster changes, which gives the same clusters
	// (D73).
	if !b.inError {
		/* Extend start */
		if cluster != b.outInfo[start].Cluster {
			for start != 0 && b.outInfo[start-1].Cluster == b.outInfo[start].Cluster {
				start--
			}
		}

		/* Extend end */
		if cluster != b.outInfo[end-1].Cluster {
			for end < len(b.outInfo) && b.outInfo[end-1].Cluster == b.outInfo[end].Cluster {
				end++
			}
		}

		/* If we hit the end of out-buffer, continue in buffer. */
		if end == len(b.outInfo) && b.outInfo[end-1].Cluster != cluster {
			endC := b.outInfo[end-1].Cluster
			i := b.idx
			for ; i < len(b.Info) && b.Info[i].Cluster == endC; i++ {
				b.Info[i].setCluster(cluster, 0)
			}
			b.maxOps -= i - b.idx
		}
	}

	b.spendOps(end - start)

	for i := start; i < end; i++ {
		b.outInfo[i].setCluster(cluster, 0)
	}
}

func (b *Buffer) mergeOutClusters(start, end int) {
	if end-start < 2 {
		return
	}
	if !b.ClusterLevel.isMonotone() {
		return
	}
	b.mergeOutClustersImpl(start, end)
}

func (b *Buffer) mergeOutGraphemeClusters(start, end int) {
	if end-start < 2 {
		return
	}
	// okage: at the levels of characters, the glyphs are unsafe to break,
	// as in HarfBuzz 15.2.0. HarfBuzz 15.1.0 set no flag (D97).
	if !b.ClusterLevel.isGraphemes() {
		b.unsafeToBreakInOutbuffer(start, end)
		return
	}
	b.mergeOutClustersImpl(start, end)
}
