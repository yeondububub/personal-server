package media

import (
	"slices"
	"testing"
)

func TestBuildConvertFFmpegArgs(t *testing.T) {
	// Software H.264 + AAC copy (HEVC -> H.264, AAC -> copy)
	swArgs := BuildConvertFFmpegArgs("/tmp/in.mkv", "/tmp/out.mp4", "", false, true)
	if !slices.Contains(swArgs, "libx264") || !slices.Contains(swArgs, "+faststart") {
		t.Fatalf("expected libx264 and +faststart in swArgs: %v", swArgs)
	}
	// Check audio copy
	foundAudioCopy := false
	for i := 0; i < len(swArgs)-1; i++ {
		if swArgs[i] == "-c:a" && swArgs[i+1] == "copy" {
			foundAudioCopy = true
		}
	}
	if !foundAudioCopy {
		t.Fatalf("expected -c:a copy in swArgs: %v", swArgs)
	}

	// VAAPI H.264 + AAC transcode
	vaArgs := BuildConvertFFmpegArgs("/tmp/in.mkv", "/tmp/out.mp4", "/dev/dri/renderD128", false, false)
	if !slices.Contains(vaArgs, "h264_vaapi") || !slices.Contains(vaArgs, "aac") {
		t.Fatalf("expected h264_vaapi and aac in vaArgs: %v", vaArgs)
	}

	// Copy video + AAC transcode (remux H.264 MKV -> MP4)
	cpArgs := BuildConvertFFmpegArgs("/tmp/in.mkv", "/tmp/out.mp4", "/dev/dri/renderD128", true, false)
	if slices.Contains(cpArgs, "h264_vaapi") {
		t.Fatalf("did not expect vaapi when copyVideo=true: %v", cpArgs)
	}
}

func TestParseFFmpegProgressSec(t *testing.T) {
	if sec, ok := parseFFmpegProgressSec("out_time_us=12500000"); !ok || sec != 12.5 {
		t.Fatalf("expected 12.5s, got %v (ok=%v)", sec, ok)
	}
	if _, ok := parseFFmpegProgressSec("bitrate=1200kbits/s"); ok {
		t.Fatalf("expected non-time line to return false")
	}
}
