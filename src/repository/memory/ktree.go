package memory

import (
	"fmt"
	"jakegodsall/ktree/src/domain"

	"github.com/google/uuid"
)

type KTreeRepository struct {
	trees []*domain.KTree
}

func NewKTreeRepository() *KTreeRepository {
	return &KTreeRepository{}
}

func (r *KTreeRepository) GetAll() ([]*domain.KTree, error) {
	return r.trees, nil
}

func (r *KTreeRepository) Create(tree *domain.KTree) error {
	r.trees = append(r.trees, tree)
	return nil
}

func (r *KTreeRepository) FindByID(id uuid.UUID) (*domain.KTree, error) {
	for _, k := range r.trees {
		if k.ID == id {
			return k, nil
		}
	}

	return nil, fmt.Errorf("no knowledge tree found for id %s", id.String())
}

func (r *KTreeRepository) FindByName(name string) (*domain.KTree, error) {
	for _, k := range r.trees {
		if k.Name == name {
			return k, nil
		}
	}

	return nil, fmt.Errorf("no knowledge tree found with name %s", name)
}

func (r *KTreeRepository) DeleteByID(id uuid.UUID) error {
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
