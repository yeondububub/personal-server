package media_test

import (
	"strings"
	"testing"

	"personal-server/internal/media"
)

func TestConvertSRTToVTT(t *testing.T) {
	srt := "1\r\n00:00:01,250 --> 00:00:04,500\r\n안녕하세요!\r\n"
	vtt := media.ConvertSRTToVTT(srt)
	if !strings.HasPrefix(vtt, "WEBVTT\n\n") {
		t.Fatalf("missing WEBVTT header: %q", vtt)
	}
	if !strings.Contains(vtt, "00:00:01.250 --> 00:00:04.500") {
		t.Fatalf("timestamps not converted: %q", vtt)
	}
	if !strings.Contains(vtt, "안녕하세요!") {
		t.Fatalf("caption text missing: %q", vtt)
	}
}

func TestConvertSMIToVTT(t *testing.T) {
	smi := `<SAMI><HEAD><TITLE>Sample</TITLE></HEAD><BODY>
<SYNC Start=1500><P Class=KRCC>첫 번째 대사<br>두 번째 줄
<SYNC Start=3200><P Class=KRCC>&nbsp;
<SYNC Start=5000><P Class=KRCC>마지막 대사
</BODY></SAMI>`
	vtt := media.ConvertSMIToVTT(smi)
	if !strings.Contains(vtt, "00:00:01.500 --> 00:00:03.200") {
		t.Fatalf("expected first cue range in VTT, got:\n%s", vtt)
	}
	if !strings.Contains(vtt, "첫 번째 대사\n두 번째 줄") {
		t.Fatalf("expected multiline SMI text in VTT, got:\n%s", vtt)
	}
	if !strings.Contains(vtt, "00:00:05.000 --> 00:00:09.000") {
		t.Fatalf("expected final cue fallback duration in VTT, got:\n%s", vtt)
	}
}

func TestConvertASSToVTT(t *testing.T) {
	ass := `[Script Info]
Title: Test ASS

[Events]
Format: Layer, Start, End, Style, Name, MarginL, MarginR, MarginV, Effect, Text
Dialogue: 0,0:00:01.25,0:00:04.50,Default,,0,0,0,,{\pos(640,680)}첫 번째, 쉼표 포함\N두 번째 줄
Dialogue: 0,0:00:05.00,0:00:07.00,Sign,,0,0,0,,{\p1}m 0 0 l 100 0 100 100
`
	vtt := media.ConvertASSToVTT(ass)
	if !strings.Contains(vtt, "00:00:01.250 --> 00:00:04.500") {
		t.Fatalf("expected ASS timestamp converted to VTT, got:\n%s", vtt)
	}
	if !strings.Contains(vtt, "첫 번째, 쉼표 포함\n두 번째 줄") {
		t.Fatalf("expected ASS dialogue with comma and newline, got:\n%s", vtt)
	}
	if strings.Contains(vtt, "m 0 0 l 100") {
		t.Fatalf("expected vector drawing cue to be stripped, got:\n%s", vtt)
	}
}
