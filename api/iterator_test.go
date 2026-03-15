package api

import (
	"errors"
	"testing"

	"github.com/nmaupu/pennyvat/model"
)

type testItem struct {
	Value string
}

type testResponse struct {
	items      []testItem
	hasMore    bool
	nextCursor string
}

func (r *testResponse) GetItems() []testItem      { return r.items }
func (r *testResponse) GetHasMore() bool           { return r.hasMore }
func (r *testResponse) GetNextCursor() string      { return r.nextCursor }

var _ model.PennylaneResponder[testItem] = (*testResponse)(nil)

func TestCollectAll_SinglePage(t *testing.T) {
	listFunc := func(_ []model.FilterEntry, _ string) (*testResponse, error) {
		return &testResponse{
			items:   []testItem{{Value: "a"}, {Value: "b"}},
			hasMore: false,
		}, nil
	}

	it := NewIterator(nil, listFunc)
	items, err := it.CollectAll()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}
	if items[0].Value != "a" || items[1].Value != "b" {
		t.Errorf("unexpected items: %+v", items)
	}
}

func TestCollectAll_MultiplePages(t *testing.T) {
	call := 0
	listFunc := func(_ []model.FilterEntry, cursor string) (*testResponse, error) {
		call++
		switch call {
		case 1:
			return &testResponse{
				items:      []testItem{{Value: "a"}},
				hasMore:    true,
				nextCursor: "page2",
			}, nil
		case 2:
			if cursor != "page2" {
				t.Fatalf("expected cursor 'page2', got %q", cursor)
			}
			return &testResponse{
				items:      []testItem{{Value: "b"}, {Value: "c"}},
				hasMore:    true,
				nextCursor: "page3",
			}, nil
		case 3:
			return &testResponse{
				items:   []testItem{{Value: "d"}},
				hasMore: false,
			}, nil
		default:
			t.Fatal("too many calls")
			return nil, nil
		}
	}

	it := NewIterator(nil, listFunc)
	items, err := it.CollectAll()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(items) != 4 {
		t.Fatalf("expected 4 items, got %d", len(items))
	}
}

func TestCollectAll_Error(t *testing.T) {
	listFunc := func(_ []model.FilterEntry, _ string) (*testResponse, error) {
		return nil, errors.New("api failure")
	}

	it := NewIterator(nil, listFunc)
	_, err := it.CollectAll()
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if err.Error() != "api failure" {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestCollectAll_EmptyResult(t *testing.T) {
	listFunc := func(_ []model.FilterEntry, _ string) (*testResponse, error) {
		return &testResponse{items: nil, hasMore: false}, nil
	}

	it := NewIterator(nil, listFunc)
	items, err := it.CollectAll()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(items) != 0 {
		t.Fatalf("expected 0 items, got %d", len(items))
	}
}

func TestCollectAll_StuckCursor(t *testing.T) {
	listFunc := func(_ []model.FilterEntry, _ string) (*testResponse, error) {
		return &testResponse{
			items:      []testItem{{Value: "a"}},
			hasMore:    true,
			nextCursor: "",
		}, nil
	}

	it := NewIterator(nil, listFunc)
	_, err := it.CollectAll()
	if err == nil {
		t.Fatal("expected error for stuck cursor")
	}
}
