// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector

package scene

import (
	"encoding/json"
	"maps"
	"testing"
)

// Como la plantilla de NIKKE: interruptores «newproperty…» que muestran u ocultan grupos; lo que son se sabe por lo
// que llevan dentro.
func TestFeaturesFromObjects(t *testing.T) {
	var objs []map[string]any
	json.Unmarshal([]byte(`[
		{"id": 1, "name": "Music Player Asset 界面", "visible": {"user": "newproperty", "value": true}},
		{"id": 2, "name": "外部标题", "parent": 1, "text": {"script": "engine.registerAsset; mediaPropertiesChanged"}},
		{"id": 3, "name": "时钟系统【根目录】", "visible": {"user": "newproperty24", "value": true}},
		{"id": 4, "name": "时钟", "parent": 3, "text": {"script": "let d = new Date(); return d.getHours();"}},
		{"id": 5, "name": "Audio visualizer", "visible": {"user": "newproperty1", "value": true}},
		{"id": 6, "name": "cherry blossoms on cursor", "visible": {"user": {"name": "huaban", "condition": "true"}}},
		{"id": 7, "name": "帧率显示", "visible": {"user": "newproperty46", "value": false}},
		{"id": 8, "name": "背景", "visible": {"user": "fondo", "value": true}}
	]`), &objs)
	got := features(objs)
	want := map[string]string{"newproperty": FeatureMusic, "newproperty24": FeatureClock, "newproperty1": FeatureAudio,
		"huaban": FeatureMouse, "newproperty46": FeatureFPS}
	if !maps.Equal(got, want) {
		t.Fatalf("features = %v", got)
	}
}

func TestFeatureOfName(t *testing.T) {
	for name, want := range map[[2]string]string{
		{"show_media", "显示音乐小窗 / Show Media Widget"}: FeatureMusic,
		{"show_clock", "显示时钟 / Show Clock"}:          FeatureClock,
		{"audio_enabled", "音频响应 / Audio Reactive"}:   FeatureAudio,
		{"enable_lut", "电影 64³ LUT 调色"}:              "",
	} {
		if got := FeatureOfName(name[0], name[1]); got != want {
			t.Errorf("%v → %q, no %q", name, got, want)
		}
	}
}
