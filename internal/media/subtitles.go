package media

import (
	"bytes"
	"fmt"
	"html"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"

	"golang.org/x/text/encoding/korean"
	"golang.org/x/text/transform"
)

type SubtitleTrack struct {
	Name   string `json:"name"`
	Format string `json:"format"`
	Rel    string `json:"relPath"`
}

func FindSiblingSubtitles(videoRealPath, videoCleanRel string) []SubtitleTrack {
	dir := filepath.Dir(videoRealPath)
	base := filepath.Base(videoRealPath)
	stem := strings.TrimSuffix(base, filepath.Ext(base))
	relDir := filepath.ToSlash(filepath.Dir(filepath.FromSlash(videoCleanRel)))
	if relDir == "." {
		relDir = ""
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}

	var tracks []SubtitleTrack
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		ext := strings.ToLower(filepath.Ext(name))
		if ext != ".vtt" && ext != ".srt" && ext != ".smi" && ext != ".sami" && ext != ".ass" && ext != ".ssa" {
			continue
		}
		entryStem := strings.TrimSuffix(name, filepath.Ext(name))
		if !strings.EqualFold(entryStem, stem) && !strings.HasPrefix(strings.ToLower(entryStem), strings.ToLower(stem)+".") {
			continue
		}

		label := "한국어 / 기본"
		if len(entryStem) > len(stem)+1 {
			label = entryStem[len(stem)+1:]
		} else {
			label = strings.TrimPrefix(ext, ".")
		}
		subRel := name
		if relDir != "" {
			subRel = relDir + "/" + name
		}
		tracks = append(tracks, SubtitleTrack{
			Name:   label,
			Format: strings.TrimPrefix(ext, "."),
			Rel:    subRel,
		})
	}

	sort.Slice(tracks, func(i, j int) bool {
		return tracks[i].Rel < tracks[j].Rel
	})
	return tracks
}

func LoadAsWebVTT(realPath string) ([]byte, error) {
	raw, err := os.ReadFile(realPath)
	if err != nil {
		return nil, err
	}
	text := decodeTextUTF8(raw)
	ext := strings.ToLower(filepath.Ext(realPath))
	switch ext {
	case ".vtt":
		return []byte(text), nil
	case ".srt":
		return []byte(ConvertSRTToVTT(text)), nil
	case ".smi", ".sami":
		return []byte(ConvertSMIToVTT(text)), nil
	case ".ass", ".ssa":
		return []byte(ConvertASSToVTT(text)), nil
	default:
		return nil, fmt.Errorf("unsupported subtitle format: %s", ext)
	}
}

func decodeTextUTF8(raw []byte) string {
	raw = bytes.TrimPrefix(raw, []byte{0xEF, 0xBB, 0xBF})
	if utf8.Valid(raw) {
		return string(raw)
	}
	decoded, _, err := transform.Bytes(korean.EUCKR.NewDecoder(), raw)
	if err == nil && utf8.Valid(decoded) {
		return string(decoded)
	}
	return string(raw)
}

var srtTimestampRe = regexp.MustCompile(`(\d{2}:\d{2}:\d{2}),(\d{3})\s*-->\s*(\d{2}:\d{2}:\d{2}),(\d{3})`)

func ConvertSRTToVTT(srt string) string {
	normalized := strings.ReplaceAll(srt, "\r\n", "\n")
	normalized = strings.ReplaceAll(normalized, "\r", "\n")
	converted := srtTimestampRe.ReplaceAllString(normalized, "$1.$2 --> $3.$4")
	return "WEBVTT\n\n" + strings.TrimSpace(converted) + "\n"
}

var (
	smiSyncRe    = regexp.MustCompile(`(?i)<sync\b[^>]*start\s*=\s*["']?(\d+)["']?[^>]*>`)
	smiBrRe      = regexp.MustCompile(`(?i)<br\s*/?>`)
	smiCommentRe = regexp.MustCompile(`(?s)<!--.*?-->`)
	smiStyleRe   = regexp.MustCompile(`(?is)<style\b[^>]*>.*?</style>`)
	smiHeadRe    = regexp.MustCompile(`(?is)<head\b[^>]*>.*?</head>`)
	smiTagRe     = regexp.MustCompile(`<[^>]+>`)
)

type smiCue struct {
	startMs int64
	text    string
}

func formatVTTTime(ms int64) string {
	if ms < 0 {
		ms = 0
	}
	hours := ms / 3_600_000
	ms %= 3_600_000
	mins := ms / 60_000
	ms %= 60_000
	secs := ms / 1_000
	millis := ms % 1_000
	return fmt.Sprintf("%02d:%02d:%02d.%03d", hours, mins, secs, millis)
}

func ConvertSMIToVTT(smi string) string {
	clean := smiCommentRe.ReplaceAllString(smi, "")
	clean = smiHeadRe.ReplaceAllString(clean, "")
	clean = smiStyleRe.ReplaceAllString(clean, "")

	matches := smiSyncRe.FindAllStringSubmatchIndex(clean, -1)
	if len(matches) == 0 {
		return "WEBVTT\n\n"
	}

	cues := make([]smiCue, 0, len(matches))
	for i, m := range matches {
		startStr := clean[m[2]:m[3]]
		startMs, err := strconv.ParseInt(startStr, 10, 64)
		if err != nil {
			continue
		}
		bodyStart := m[1]
		bodyEnd := len(clean)
		if i+1 < len(matches) {
			bodyEnd = matches[i+1][0]
		}
		segment := clean[bodyStart:bodyEnd]
		segment = smiBrRe.ReplaceAllString(segment, "\n")
		segment = smiTagRe.ReplaceAllString(segment, "")
		segment = strings.ReplaceAll(segment, "&nbsp;", " ")
		segment = html.UnescapeString(segment)

		lines := strings.Split(segment, "\n")
		kept := make([]string, 0, len(lines))
		for _, line := range lines {
			trimmed := strings.TrimSpace(line)
			if trimmed != "" {
				kept = append(kept, trimmed)
			}
		}
		cues = append(cues, smiCue{
			startMs: startMs,
			text:    strings.Join(kept, "\n"),
		})
	}

	var b strings.Builder
	b.WriteString("WEBVTT\n\n")
	for i, cue := range cues {
		if cue.text == "" {
			continue
		}
		endMs := cue.startMs + 4000
		if i+1 < len(cues) && cues[i+1].startMs > cue.startMs {
			endMs = cues[i+1].startMs
		}
		b.WriteString(formatVTTTime(cue.startMs))
		b.WriteString(" --> ")
		b.WriteString(formatVTTTime(endMs))
		b.WriteString("\n")
		b.WriteString(cue.text)
		b.WriteString("\n\n")
	}
	return b.String()
}

var (
	assTagRe     = regexp.MustCompile(`\{[^}]*\}`)
	assDrawingRe = regexp.MustCompile(`\{\\[^}]*p[1-9][^}]*\}`)
)

func parseASSTimeMs(raw string) (int64, bool) {
	raw = strings.TrimSpace(raw)
	parts := strings.Split(raw, ":")
	if len(parts) != 3 {
		return 0, false
	}
	h, err1 := strconv.ParseInt(parts[0], 10, 64)
	m, err2 := strconv.ParseInt(parts[1], 10, 64)
	if err1 != nil || err2 != nil {
		return 0, false
	}
	secParts := strings.Split(strings.ReplaceAll(parts[2], ",", "."), ".")
	s, err3 := strconv.ParseInt(secParts[0], 10, 64)
	if err3 != nil {
		return 0, false
	}
	var ms int64
	if len(secParts) > 1 {
		frac := secParts[1]
		if len(frac) > 3 {
			frac = frac[:3]
		}
		for len(frac) < 3 {
			frac += "0"
		}
		if v, err := strconv.ParseInt(frac, 10, 64); err == nil {
			ms = v
		}
	}
	return ((h*60+m)*60+s)*1000 + ms, true
}

func ConvertASSToVTT(ass string) string {
	normalized := strings.ReplaceAll(ass, "\r\n", "\n")
	normalized = strings.ReplaceAll(normalized, "\r", "\n")

	startIdx, endIdx, textIdx := 1, 2, 9
	inEvents := false

	type assCue struct {
		startMs int64
		endMs   int64
		text    string
	}
	var cues []assCue

	for _, rawLine := range strings.Split(normalized, "\n") {
		line := strings.TrimSpace(rawLine)
		if line == "" || strings.HasPrefix(line, ";") {
			continue
		}
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			inEvents = strings.EqualFold(line, "[Events]")
			continue
		}
		if inEvents && strings.HasPrefix(strings.ToLower(line), "format:") {
			cols := strings.Split(line[len("format:"):], ",")
			for idx, col := range cols {
				switch strings.ToLower(strings.TrimSpace(col)) {
				case "start":
					startIdx = idx
				case "end":
					endIdx = idx
				case "text":
					textIdx = idx
				}
			}
			continue
		}
		if !strings.HasPrefix(strings.ToLower(line), "dialogue:") {
			continue
		}
		payload := strings.TrimSpace(line[len("dialogue:"):])
		fields := strings.SplitN(payload, ",", textIdx+1)
		if len(fields) <= textIdx || len(fields) <= startIdx || len(fields) <= endIdx {
			continue
		}
		startMs, ok1 := parseASSTimeMs(fields[startIdx])
		endMs, ok2 := parseASSTimeMs(fields[endIdx])
		if !ok1 || !ok2 || endMs <= startMs {
			continue
		}
		rawText := fields[textIdx]
		if assDrawingRe.MatchString(rawText) {
			continue
		}
		cleaned := assTagRe.ReplaceAllString(rawText, "")
		cleaned = strings.ReplaceAll(cleaned, `\N`, "\n")
		cleaned = strings.ReplaceAll(cleaned, `\n`, "\n")
		cleaned = strings.ReplaceAll(cleaned, `\h`, " ")

		lines := strings.Split(cleaned, "\n")
		kept := make([]string, 0, len(lines))
		for _, l := range lines {
			t := strings.TrimSpace(l)
			if t != "" {
				kept = append(kept, t)
			}
		}
		if len(kept) == 0 {
			continue
		}
		cues = append(cues, assCue{
			startMs: startMs,
			endMs:   endMs,
			text:    strings.Join(kept, "\n"),
		})
	}

	sort.SliceStable(cues, func(i, j int) bool {
		if cues[i].startMs != cues[j].startMs {
			return cues[i].startMs < cues[j].startMs
		}
		return cues[i].endMs < cues[j].endMs
	})

	var b strings.Builder
	b.WriteString("WEBVTT\n\n")
	for _, cue := range cues {
		b.WriteString(formatVTTTime(cue.startMs))
		b.WriteString(" --> ")
		b.WriteString(formatVTTTime(cue.endMs))
		b.WriteString("\n")
		b.WriteString(cue.text)
		b.WriteString("\n\n")
	}
	return b.String()
}
