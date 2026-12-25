package recommendation

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	svcDto "winx-recommendation/internal/app/domain/core/dto/services/recommendation"
	candidateRepo "winx-recommendation/internal/app/domain/repositories/candidate"
	preferencesRepo "winx-recommendation/internal/app/domain/repositories/preferences"
	"winx-recommendation/internal/app/models/models"
	"winx-recommendation/pkg/cache"
)

type fakeCandidates []candidateRepo.Row

func (f fakeCandidates) Score(context.Context, int64, preferencesRepo.UserContext) ([]candidateRepo.Row, error) {
	return f, nil
}

type fakePreferences []string

func (f fakePreferences) GetUserContext(context.Context, int64) (preferencesRepo.UserContext, error) {
	return preferencesRepo.UserContext{
		Preferences: models.MatchingPreferences{MinAge: 18, MaxAge: 99, InterestedIn: []string(f)},
	}, nil
}

type fakeMeta map[int64]models.ProfileMeta

func (f fakeMeta) GetByUserID(_ context.Context, id int64) (models.ProfileMeta, error) {
	return f[id], nil
}

func (f fakeMeta) GetByUserIDs(context.Context, []int64) (map[int64]models.ProfileMeta, error) {
	return f, nil
}

// emptyCache misses on every read; methods List does not use are left nil.
type emptyCache struct{ cache.Cache }

func (emptyCache) Get(context.Context, string) ([]byte, error) { return nil, errors.New("miss") }
func (emptyCache) Set(context.Context, string, []byte, time.Duration) error {
	return nil
}
func (emptyCache) MGet(context.Context, ...string) (map[string][]byte, error) { return nil, nil }

func TestListMatchesGenderPreferencesBothWays(t *testing.T) {
	const viewer = int64(1)
	profile := func(gender string, interestedIn ...string) models.ProfileMeta {
		return models.ProfileMeta{Gender: gender, BirthDate: "2000-01-01", InterestedIn: interestedIn}
	}
	candidates := map[int64]models.ProfileMeta{
		2: profile("man", "everyone"),
		3: profile("man", "woman"),
		4: profile("man", "man"),
		5: profile("woman", "everyone"),
		6: profile("woman", "man"),
	}

	tests := []struct {
		name         string
		interestedIn []string
		want         []int64
	}{
		{"everyone sees all genders that are open to the viewer", []string{"everyone"}, []int64{2, 3, 5}},
		{"one gender still filters the others out", []string{"man"}, []int64{2, 3}},
		{"everyone next to a gender is not narrowed", []string{"man", "everyone"}, []int64{2, 3, 5}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			meta := fakeMeta{viewer: profile("woman", tt.interestedIn...)}
			rows := fakeCandidates{}
			for id := int64(2); id <= 6; id++ {
				meta[id] = candidates[id]
				rows = append(rows, candidateRepo.Row{UserID: id})
			}
			svc := &service{candidateRepo: rows, preferencesRepo: fakePreferences(tt.interestedIn), metaRepo: meta, cache: emptyCache{}}

			list, err := svc.List(context.Background(), svcDto.ListDTO{UserID: viewer})
			if err != nil {
				t.Fatal(err)
			}
			got := make([]int64, 0, len(list))
			for _, c := range list {
				got = append(got, c.UserID)
			}
			if !slices.Equal(got, tt.want) {
				t.Fatalf("candidates = %v, want %v", got, tt.want)
			}
		})
	}
}
