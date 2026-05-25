package search

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/photoprism/photoprism/internal/entity"
	"github.com/photoprism/photoprism/internal/form"
)

func TestPhotosFilterMemories(t *testing.T) {
	searchTimeOrig := searchTime
	searchTime = func() time.Time {
		return time.Date(2026, time.November, 11, 12, 0, 0, 0, time.UTC)
	}
	defer func() {
		searchTime = searchTimeOrig
	}()

	f := form.SearchPhotos{
		Memories: true,
		Merged:   true,
	}

	photos, _, err := Photos(f)

	if err != nil {
		t.Fatal(err)
	}

	assert.NotEmpty(t, photos)

	for _, photo := range photos {
		assert.Greater(t, photo.PhotoYear, entity.UnknownYear)
		assert.Less(t, photo.PhotoYear, 2026)
		assert.Equal(t, 11, photo.PhotoMonth)
		assert.Equal(t, 11, photo.PhotoDay)
	}
}
