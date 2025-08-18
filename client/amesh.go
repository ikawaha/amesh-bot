package client

import (
	"bytes"
	"fmt"
	"image/gif"
	"image/png"
	"time"

	"github.com/otiai10/amesh/lib/amesh"
)

// AmeshImageResult represents the result of fetching an amesh image
type AmeshImageResult struct {
	Image *bytes.Buffer
	Time  time.Time
}

// GetAmeshImage returns the current amesh image with terrain and place maps merged
func GetAmeshImage() (*AmeshImageResult, error) {
	now := time.Now()
	entry := amesh.GetEntry(now)

	// 地形図と地名図を含めて画像を取得
	merged, err := entry.GetImage(true, true)
	if err != nil {
		return nil, fmt.Errorf("failed to get image: %w", err)
	}

	// PNG形式でエンコード
	var buf bytes.Buffer
	if err := png.Encode(&buf, merged); err != nil {
		return nil, fmt.Errorf("failed to encode PNG: %w", err)
	}

	return &AmeshImageResult{
		Image: &buf,
		Time:  entry.Time,
	}, nil
}

// AmeshAnimationResult represents the result of fetching an amesh animation
type AmeshAnimationResult struct {
	Image     *bytes.Buffer
	StartTime time.Time
	EndTime   time.Time
}

// GetAmeshAnimationGif returns an animated GIF of the amesh radar data
func GetAmeshAnimationGif() (*AmeshAnimationResult, error) {
	now := time.Now()
	entries := amesh.GetEntries(now.Add(-40*time.Minute), now)
	g, err := entries.ToGif(500, false)
	if err != nil {
		return nil, fmt.Errorf("failed to create GIF: %w", err)
	}
	var buf bytes.Buffer
	if err := gif.EncodeAll(&buf, g); err != nil {
		return nil, fmt.Errorf("failed to encode GIF: %w", err)
	}
	var startTime, endTime time.Time
	if len(entries) > 0 {
		startTime = entries[0].Time
		endTime = entries[len(entries)-1].Time
	}
	return &AmeshAnimationResult{
		Image:     &buf,
		StartTime: startTime,
		EndTime:   endTime,
	}, nil
}
