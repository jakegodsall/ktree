package memory

import (
	"context"
	"fmt"
	"jakegodsall/ktree/src/domain"
	"sort"
	"strings"

	"github.com/google/uuid"
)

type KTreeRepository struct {
	trees []*domain.KTree
}

func NewKTreeRepository() *KTreeRepository {
	return &KTreeRepository{}
}

func (r *KTreeRepository) GetAll(_ context.Context) ([]*domain.KTree, error) {
	return append([]*domain.KTree{}, r.trees...), nil
}

func (r *KTreeRepository) GetAllSorted(_ context.Context) ([]*domain.KTree, error) {
	out := append([]*domain.KTree{}, r.trees...)
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

func (r *KTreeRepository) Create(_ context.Context, tree *domain.KTree) error {
	r.trees = append(r.trees, tree)
	return nil
}

func (r *KTreeRepository) FindByID(_ context.Context, id uuid.UUID) (*domain.KTree, error) {
	for _, k := range r.trees {
		if k.ID == id {
			return k, nil
		}
	}

	return nil, fmt.Errorf("no knowledge tree found for id %s", id.String())
}

func (r *KTreeRepository) FindByName(_ context.Context, name string) (*domain.KTree, error) {
	lower := strings.ToLower(name)
	for _, k := range r.trees {
		if strings.ToLower(k.Name) == lower {
			return k, nil
		}
	}

	return nil, fmt.Errorf("no knowledge tree found with name %s", name)
}

func (r *KTreeRepository) Rename(_ context.Context, id uuid.UUID, name string) error {
	for _, k := range r.trees {
		if k.ID == id {
			k.Name = name
			return nil
		}
	}

	return fmt.Errorf("no knowledge tree found for id %s", id.String())
}

func (r *KTreeRepository) DeleteByID(_ context.Context, id uuid.UUID) error {
	idx := -1

	for i, k := range r.trees {
		if k.ID == id {
			idx = i
			break
		}
	}

	if idx == -1 {
		return fmt.Errorf("no knowledge tree found for id %s", id.String())
	}

	r.trees = append(r.trees[:idx], r.trees[idx+1:]...)
	return nil
}
