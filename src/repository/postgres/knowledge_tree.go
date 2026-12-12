package postgres

import (
	"jakegodsall/knowledge-graph/src/domain"
	"uuid"

	"github.com/jackc/pgx/v5"
)

type KnowledgeTreeRepository struct {
	conn *pgx.Conn
}

func NewKnowledgeTreeRepository(conn *pgx.Conn) *KnowledgeTreeRepository {
	return &KnowledgeTreeRepository{conn: conn}
}

func (r *KnowledgeTreeRepository) GetAll() ([]*domain.KnowledgeTree, error) {
	return nil, nil
}

func (r *KnowledgeTreeRepository) Create(tree *domain.KnowledgeTree) error {
	return nil
}

func (r *KnowledgeTreeRepository) FindByID(id uuid.UUID) (*domain.KnowledgeTree, error) {
	return nil, nil
}

func (r *KnowledgeTreeRepository) FindByName(name string) (*domain.KnowledgeTree, error) {
	return nil, nil
}

func (r *KnowledgeTreeRepository) DeleteByID(id uuid.UUID) error {
	return nil
}
