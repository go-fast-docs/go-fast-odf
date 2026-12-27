// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package gofastodf

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/go-fast-docs/go-fast-core"
	"github.com/go-fast-docs/go-fast-core/limittest"
)

// asked is a context that counts how often its reader asks whether it is
// done, and is done from the given time on (0: never).
type asked struct {
	context.Context
	times, doneAt atomic.Int64
}

func (c *asked) Err() error {
	if n, at := c.times.Add(1), c.doneAt.Load(); at > 0 && n >= at {
		return context.Canceled
	}
	return nil
}

// checkStops checks that reading data asks at least least times whether
// the context is done, and that where it is, at any of them, Extract
// gives its error and no document.
func checkStops(t *testing.T, data []byte, opts *gofastcore.Options, least int64) {
	t.Helper()
	ctx := &asked{Context: t.Context()}
	if _, err := Extract(ctx, bytes.NewReader(data), int64(len(data)), opts); err != nil {
		t.Fatal(err)
	}
	all := ctx.times.Load()
	if all < least {
		t.Errorf("the context is asked %d times, want %d or more", all, least)
	}
	for _, at := range []int64{2, all / 4, all / 2, all * 3 / 4, all * 9 / 10} {
		ctx := &asked{Context: t.Context()}
		ctx.doneAt.Store(at)
		doc, err := Extract(ctx, bytes.NewReader(data), int64(len(data)), opts)
		if doc != nil || !errors.Is(err, context.Canceled) {
			t.Errorf("done at %d of %d: document %v, %v", at, all, doc != nil, err)
		}
	}
}

// Every slide is given what its master page holds: a file of a few
// kilobytes can ask for a million blocks, and what stops it is looked for
// at each slide.
func TestStopsInMasterPages(t *testing.T) {
	const slides = 2000
	master := `<style:master-page style:name="M"><draw:frame svg:x="1cm" svg:y="1cm" svg:width="20cm" svg:height="10cm"><draw:text-box>` +
		strings.Repeat("<text:p>A line of the master page.</text:p>", 20) + `</draw:text-box></draw:frame></style:master-page>`
	data := pack(slideMIME, "",
		limittest.Member{Name: "content.xml", Data: []byte(bodyContent(`<office:presentation>` + strings.Repeat(`<draw:page draw:master-page-name="M"/>`, slides) + `</office:presentation>`))},
		limittest.Member{Name: "styles.xml", Data: []byte(stylesXML("", "", master))})
	checkStops(t, data, nil, slides)
}
