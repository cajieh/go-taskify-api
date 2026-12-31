package models

import (
	"encoding/json"
	"net/url"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestParseTaskQuery(t *testing.T) {
	defaults, err := ParseTaskQuery(nil)
	require.NoError(t, err)
	require.Equal(t, TaskQuery{Page: 1, PageSize: 20, Sort: "created_at", Order: "desc"}, defaults)
	for _, field := range []string{"title", "updated_at", "created_at", "priority", "completed", "due_date"} {
		q, err := ParseTaskQuery(url.Values{"sort": {field}, "order": {"asc"}, "page": {"2"}, "page_size": {"100"}})
		require.NoError(t, err)
		require.Equal(t, TaskQuery{Page: 2, PageSize: 100, Sort: field, Order: "asc"}, q)
	}
	for _, raw := range []string{"page=0", "page=-1", "page=999999999999", "page_size=0", "page_size=101", "page_size=no", "sort=unknown", "order=sideways"} {
		v, err := url.ParseQuery(raw)
		require.NoError(t, err)
		_, err = ParseTaskQuery(v)
		require.Error(t, err, raw)
	}
}

func TestTaskInputDates(t *testing.T) {
	var omitted, cleared, dated TaskInput
	require.NoError(t, json.Unmarshal([]byte(`{"completed":false}`), &omitted))
	require.False(t, omitted.ClearDueDate)
	require.NotNil(t, omitted.Completed)
	require.NoError(t, json.Unmarshal([]byte(`{"due_date":null}`), &cleared))
	require.True(t, cleared.ClearDueDate)
	require.NoError(t, json.Unmarshal([]byte(`{"due_date":"2030-02-03T10:00:00Z"}`), &dated))
	require.Equal(t, 2030, dated.DueDate.Year())
	require.Error(t, json.Unmarshal([]byte(`{"due_date":"invalid"}`), &dated))
}
