package service

import (
	"context"
	"fmt"
	"jakegodsall/ktree/src/lookup"
	"jakegodsall/ktree/src/repository"

	"github.com/google/uuid"
)

type KTreeService struct {
	trees   repository.KTreeRepository
	nodes  repository.NodeRepository
}

func NewKTreeService(
	kTreeRepository repository.KTreeRepository,
	nodeRepository repository.NodeRepository,
) *KTreeService {
	return &KTreeService{
		trees: kTreeRepository,
		nodes: nodeRepository,
	}
}

func (s KTreeService) GetAllSummaries(ctx context.Context) ([]KTreeSummary, error) {
	trees, err := s.trees.GetAllSorted(ctx)

	if err != nil {
		return nil, err
	}

	summaries := []KTreeSummary{}

	for _, tree := range trees {
		total, completed, err := s.nodes.CountNodesByTree(ctx, tree.ID)
		if err != nil {
			return nil, err
		}
		summaries = append(summaries, KTreeSummary{
			ID: tree.ID,
			Name: tree.Name,
			Completed: completed,
			Total: total,
		})
	}

	return summaries, nil
}


type KTreeSummary struct {
	ID        uuid.UUID
	Name      string
	Completed int
	Total     int
}

func (k KTreeSummary) String() string {
	return fmt.Sprintf(
		"%s %s (%d/%d)",
		lookup.ShortID(k.ID),
		k.Name,
		k.Completed,
		k.Total,
	)
}
