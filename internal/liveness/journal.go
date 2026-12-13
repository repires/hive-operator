package liveness

import (
	"sort"
	"time"

	hivev1 "github.com/tuna-os/hive-operator/api/v1alpha1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func JournalFromStatus(j *hivev1.LivenessJournal) Journal {
	out := Journal{
		Heals:  map[string]Heal{},
		Panes:  map[string]PaneSeen{},
		Resets: map[string]time.Time{},
	}
	if j == nil {
		return out
	}
	for _, h := range j.Heals {
		out.Heals[h.Agent] = Heal{Count: int(h.Count), Last: h.Last.Time}
	}
	for _, p := range j.Panes {
		out.Panes[p.Agent] = PaneSeen{Hash: p.Hash, Since: p.Since.Time}
	}
	for _, r := range j.Resets {
		out.Resets[r.Provider] = r.At.Time
	}
	if j.HygieneAt != nil {
		out.HygieneAt = j.HygieneAt.Time
	}
	return out
}

func JournalToStatus(j Journal) *hivev1.LivenessJournal {
	out := &hivev1.LivenessJournal{}
	for _, a := range sortedKeys(j.Heals) {
		h := j.Heals[a]
		out.Heals = append(out.Heals, hivev1.HealRecord{Agent: a, Count: int32(h.Count), Last: metav1.NewTime(h.Last)})
	}
	for _, a := range sortedKeys(j.Panes) {
		p := j.Panes[a]
		out.Panes = append(out.Panes, hivev1.PaneRecord{Agent: a, Hash: p.Hash, Since: metav1.NewTime(p.Since)})
	}
	for _, p := range sortedKeys(j.Resets) {
		out.Resets = append(out.Resets, hivev1.ProviderReset{Provider: p, At: metav1.NewTime(j.Resets[p])})
	}
	if !j.HygieneAt.IsZero() {
		t := metav1.NewTime(j.HygieneAt)
		out.HygieneAt = &t
	}
	return out
}

func sortedKeys[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
