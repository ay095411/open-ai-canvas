package protocol

import (
	"context"
	"testing"
)

func openAIVideosCreate(t *testing.T, request GenerationRequest) RequestSpec {
	t.Helper()
	adapter := officialPackageAdapter(t, "openai-videos.yingce-plugin", "newapi")
	create, err := adapter.BuildCreate(context.Background(), RequestContext{Request: request})
	if err != nil {
		t.Fatal(err)
	}
	return create
}

func openAIVideosFileNames(files []RequestFilePart) []string {
	names := make([]string, 0, len(files))
	for _, file := range files {
		names = append(names, file.Name)
	}
	return names
}

func assertFileNames(t *testing.T, files []RequestFilePart, want []string) {
	t.Helper()
	got := openAIVideosFileNames(files)
	if len(got) != len(want) {
		t.Fatalf("file names = %#v, want %#v", got, want)
	}
	for index := range want {
		if got[index] != want[index] {
			t.Fatalf("file names = %#v, want %#v", got, want)
		}
	}
}

func TestOpenAIVideosSplitsFramesAndAudios(t *testing.T) {
	base := GenerationRequest{Model: "h3_video", Prompt: "雨夜的竹林", Duration: 5, AspectRatio: "16:9", Resolution: "768p"}

	// A single image keeps the Sora shape: one input_reference, no list.
	request := base
	request.Images = []MediaReference{{URL: "https://cdn.example/only.png", Order: 1}}
	assertFileNames(t, openAIVideosCreate(t, request).Files, []string{"input_reference"})

	// Explicit roles split the frames from the reference list.
	request = base
	request.Images = []MediaReference{
		{URL: "https://cdn.example/first.png", Role: "first_frame", Order: 1},
		{URL: "https://cdn.example/last.png", Role: "last_frame", Order: 2},
	}
	assertFileNames(t, openAIVideosCreate(t, request).Files, []string{"input_reference", "last_frame"})

	// Reference images stay a list, and the first frame keeps its own part.
	request = base
	request.Images = []MediaReference{
		{URL: "https://cdn.example/first.png", Role: "first_frame", Order: 1},
		{URL: "https://cdn.example/ref-a.png", Role: "reference_image", Order: 2},
	}
	assertFileNames(t, openAIVideosCreate(t, request).Files, []string{"input_reference", "input_reference[]"})

	// A multi-image reference workflow lists all of them in order.
	request = base
	request.Operation = "reference_to_video"
	request.Images = []MediaReference{
		{URL: "https://cdn.example/ref-a.png", Role: "reference_image", Order: 1},
		{URL: "https://cdn.example/ref-b.png", Role: "reference_image", Order: 2},
		{URL: "https://cdn.example/ref-c.png", Role: "reference_image", Order: 3},
	}
	assertFileNames(t, openAIVideosCreate(t, request).Files, []string{"input_reference[]", "input_reference[]", "input_reference[]"})

	// Reference audio travels as its own repeated part.
	request = base
	request.Operation = "reference_to_video"
	request.Images = []MediaReference{{URL: "https://cdn.example/ref.png", Role: "reference_image", Order: 1}}
	request.Audios = []MediaReference{{URL: "https://cdn.example/voice.mp3", Role: "reference_audio", Order: 1}}
	assertFileNames(t, openAIVideosCreate(t, request).Files, []string{"input_reference", "audios"})

	// A masked image is neither a frame nor a reference.
	request = base
	request.Images = []MediaReference{{URL: "https://cdn.example/mask.png", Role: "mask", Order: 1}}
	assertFileNames(t, openAIVideosCreate(t, request).Files, nil)
}
