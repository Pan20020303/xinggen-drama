package services

import (
	"encoding/json"
	"testing"
)

func TestDispatchStoryboardGeneration_PublishesMQJob(t *testing.T) {
	dispatcher := &capturingDispatcher{}
	svc := &StoryboardService{dispatcher: dispatcher}

	payload := StoryboardGenerationJobPayload{
		UserID:    9,
		TaskID:    "task-1",
		EpisodeID: "101",
		Model:     "gpt-4.1",
	}

	if err := svc.dispatchStoryboardGeneration(payload); err != nil {
		t.Fatalf("dispatch error: %v", err)
	}

	if dispatcher.job.Type != JobTypeStoryboard {
		t.Fatalf("expected job type %s, got %s", JobTypeStoryboard, dispatcher.job.Type)
	}

	var actual StoryboardGenerationJobPayload
	if err := json.Unmarshal(dispatcher.job.Payload, &actual); err != nil {
		t.Fatalf("unmarshal payload error: %v", err)
	}
	if actual.TaskID != payload.TaskID || actual.EpisodeID != payload.EpisodeID || actual.UserID != payload.UserID {
		t.Fatalf("unexpected payload: %#v", actual)
	}
	if len(dispatcher.job.Payload) > 256 {
		t.Fatalf("expected compact storyboard payload, got %d bytes", len(dispatcher.job.Payload))
	}
}
