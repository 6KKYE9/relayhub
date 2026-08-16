package proxy

import (
	"encoding/json"
	"net/http"
	"sort"

	"github.com/kkye69/relayhub/internal/stats"
)

func sortByPrefixLen(bs []Backend) {
	sort.SliceStable(bs, func(i, j int) bool {
		return len(bs[i].PathPrefix) > len(bs[j].PathPrefix)
	})
}

func writeStats(w http.ResponseWriter, st *stats.Stats) {
	snaps := st.Snapshot()
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(map[string]any{"backends": snaps}); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}
