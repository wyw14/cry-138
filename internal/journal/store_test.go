package journal_test

import (
	"testing"
	"time"

	"github.com/wyw14/cry-138/internal/journal"
	"github.com/wyw14/cry-138/internal/model"
)

func TestStorePersistsAndReplaysEvents(t *testing.T) {
	store, err := journal.NewStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	event := model.Event{ID: "event-1", Sequence: 1, Kind: "campaign-started", CampaignID: "campaign-1", RecordedAt: time.Now().UTC()}
	if err := store.Append(event); err != nil {
		t.Fatal(err)
	}
	events, err := store.Events()
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 1 || events[0].ID != event.ID {
		t.Fatalf("unexpected events: %#v", events)
	}
}

func TestStoreWritesAtomicSnapshot(t *testing.T) {
	store, err := journal.NewStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	snapshot := model.EmptySnapshot("revision-1", time.Now().UTC())
	snapshot.Sequence = 7
	if err := store.SaveSnapshot(snapshot); err != nil {
		t.Fatal(err)
	}
	loaded, err := store.LoadSnapshot()
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Revision != snapshot.Revision || loaded.Sequence != snapshot.Sequence {
		t.Fatalf("unexpected snapshot: %#v", loaded)
	}
}
