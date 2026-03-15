package api

import (
	"fmt"

	"github.com/nmaupu/pennyvat/model"
)

type ListFunc[Item any, Resp model.PennylaneResponder[Item]] func(filter []model.FilterEntry, cursor string) (Resp, error)

type Iterator[Item any, Resp model.PennylaneResponder[Item]] struct {
	filter    []model.FilterEntry
	cursor    string
	started   bool
	finished  bool
	lastItems []Item
	err       error
	listFunc  ListFunc[Item, Resp]
}

func NewIterator[Item any, Resp model.PennylaneResponder[Item]](filter []model.FilterEntry, listFunc ListFunc[Item, Resp]) *Iterator[Item, Resp] {
	return &Iterator[Item, Resp]{
		filter:   filter,
		listFunc: listFunc,
	}
}

func (it *Iterator[Item, Resp]) Next() bool {
	if it.finished || it.err != nil {
		return false
	}

	resp, err := it.listFunc(it.filter, it.cursor)
	if err != nil {
		it.err = err
		return false
	}

	it.started = true
	it.lastItems = resp.GetItems()

	if resp.GetHasMore() {
		if resp.GetNextCursor() == "" {
			it.err = fmt.Errorf("pagination inconsistent: has_more=true but next_cursor is empty")
			return false
		}
		if resp.GetNextCursor() == it.cursor {
			it.err = fmt.Errorf("pagination stuck: next_cursor did not advance")
			return false
		}
		it.cursor = resp.GetNextCursor()
	} else {
		it.finished = true
	}

	return len(it.lastItems) > 0 || !it.finished
}

func (it *Iterator[Item, Resp]) Items() []Item {
	return it.lastItems
}

func (it *Iterator[Item, Resp]) Err() error {
	return it.err
}

func (it *Iterator[Item, Resp]) CollectAll() ([]Item, error) {
	var all []Item
	for it.Next() {
		all = append(all, it.Items()...)
	}
	if err := it.Err(); err != nil {
		return nil, err
	}
	return all, nil
}
