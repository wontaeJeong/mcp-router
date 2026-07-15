package store

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"mcp-router/apps/router/internal/admin"
	"mcp-router/apps/router/internal/rewrite"
)

type RewriteRuleStore struct {
	pool *pgxpool.Pool
}

var _ admin.RewriteRuleRepository = (*RewriteRuleStore)(nil)
var _ rewrite.Repository = (*RewriteRuleStore)(nil)

func NewRewriteRuleStore(pool *pgxpool.Pool) *RewriteRuleStore {
	return &RewriteRuleStore{pool: pool}
}

func (store *RewriteRuleStore) Create(ctx context.Context, write admin.RewriteRuleWrite) (admin.RewriteRule, error) {
	id, err := newUUID()
	if err != nil {
		return admin.RewriteRule{}, err
	}
	operations, err := marshalOperations(write.Operations)
	if err != nil {
		return admin.RewriteRule{}, err
	}
	rule, err := store.queryRule(ctx, createRuleSQL, id, write.RouteID, write.Name, write.Enabled, write.Priority,
		nullString(write.MatchMethod), nullString(write.MatchName), operations)
	if isUniqueViolation(err) {
		return admin.RewriteRule{}, admin.ErrConflict
	}
	return rule, err
}

func (store *RewriteRuleStore) Get(ctx context.Context, routeID string, ruleID string) (admin.RewriteRule, error) {
	rule, err := store.queryRule(ctx, getRuleSQL, routeID, ruleID)
	if errors.Is(err, pgx.ErrNoRows) {
		return admin.RewriteRule{}, admin.ErrRuleNotFound
	}
	return rule, err
}

func (store *RewriteRuleStore) ListByRouteID(ctx context.Context, routeID string) ([]admin.RewriteRule, error) {
	return store.list(ctx, listRulesSQL, routeID)
}

func (store *RewriteRuleStore) Update(ctx context.Context, write admin.RewriteRuleWrite) (admin.RewriteRule, error) {
	operations, err := marshalOperations(write.Operations)
	if err != nil {
		return admin.RewriteRule{}, err
	}
	rule, err := store.queryRule(ctx, updateRuleSQL, write.ID, write.RouteID, write.Name, write.Enabled, write.Priority,
		nullString(write.MatchMethod), nullString(write.MatchName), operations, write.Version)
	if errors.Is(err, pgx.ErrNoRows) {
		return admin.RewriteRule{}, admin.ErrConflict
	}
	if isUniqueViolation(err) {
		return admin.RewriteRule{}, admin.ErrConflict
	}
	return rule, err
}

func (store *RewriteRuleStore) Delete(ctx context.Context, routeID string, ruleID string, version int64) error {
	command, err := store.pool.Exec(ctx, deleteRuleSQL, routeID, ruleID, version)
	if err != nil {
		return fmt.Errorf("delete rewrite rule: %w", err)
	}
	if command.RowsAffected() == 0 {
		return admin.ErrConflict
	}
	return nil
}

func (store *RewriteRuleStore) ListEnabledByRouteID(ctx context.Context, routeID string) ([]rewrite.RewriteRule, error) {
	rules, err := store.list(ctx, listEnabledRulesSQL, routeID)
	if err != nil {
		return nil, err
	}
	return projectRewriteRules(rules), nil
}

func projectRewriteRules(rules []admin.RewriteRule) []rewrite.RewriteRule {
	result := make([]rewrite.RewriteRule, len(rules))
	for index, rule := range rules {
		result[index] = rewrite.RewriteRule{ID: rule.ID, RouteID: rule.RouteID, Name: rule.Name, Enabled: rule.Enabled,
			Priority: rule.Priority, MatchMethod: rule.MatchMethod, MatchName: rule.MatchName, Operations: rule.Operations,
			Version: rule.Version, CreatedAt: rule.CreatedAt}
	}
	return result
}

func (store *RewriteRuleStore) list(ctx context.Context, sql string, routeID string) ([]admin.RewriteRule, error) {
	rows, err := store.pool.Query(ctx, sql, routeID)
	if err != nil {
		return nil, fmt.Errorf("list rewrite rules: %w", err)
	}
	defer rows.Close()
	rules := make([]admin.RewriteRule, 0)
	for rows.Next() {
		rule, err := scanRule(rows)
		if err != nil {
			return nil, err
		}
		rules = append(rules, rule)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate rewrite rules: %w", err)
	}
	return rules, nil
}

func (store *RewriteRuleStore) queryRule(ctx context.Context, sql string, arguments ...any) (admin.RewriteRule, error) {
	rule, err := scanRule(store.pool.QueryRow(ctx, sql, arguments...))
	if err != nil {
		return admin.RewriteRule{}, err
	}
	return rule, nil
}

type ruleScanner interface{ Scan(dest ...any) error }

func scanRule(row ruleScanner) (admin.RewriteRule, error) {
	var rule admin.RewriteRule
	var operations []byte
	var matchMethod *string
	var matchName *string
	if err := row.Scan(&rule.ID, &rule.RouteID, &rule.Name, &rule.Enabled, &rule.Priority, &matchMethod,
		&matchName, &operations, &rule.Version, &rule.CreatedAt, &rule.UpdatedAt); err != nil {
		return admin.RewriteRule{}, fmt.Errorf("scan rewrite rule: %w", err)
	}
	if matchMethod != nil {
		rule.MatchMethod = *matchMethod
	}
	if matchName != nil {
		rule.MatchName = *matchName
	}
	parsed, err := unmarshalOperations(operations)
	if err != nil {
		return admin.RewriteRule{}, err
	}
	rule.Operations = parsed
	return rule, nil
}

type persistedOperation struct {
	Op    rewrite.OperationType `json:"op"`
	Path  string                `json:"path"`
	Value json.RawMessage       `json:"value,omitempty"`
}

func marshalOperations(operations []rewrite.RewriteOperation) ([]byte, error) {
	if err := rewrite.ValidateRule(rewrite.RewriteRule{Operations: operations}); err != nil {
		return nil, admin.ErrInvalidRule
	}
	persisted := make([]persistedOperation, len(operations))
	for index, operation := range operations {
		if !validOperation(operation) {
			return nil, admin.ErrInvalidRule
		}
		persisted[index] = persistedOperation{Op: operation.Op, Path: operation.Path, Value: operation.Value}
	}
	encoded, err := json.Marshal(persisted)
	if err != nil {
		return nil, fmt.Errorf("marshal rewrite operations: %w", err)
	}
	return encoded, nil
}

func validOperation(operation rewrite.RewriteOperation) bool {
	return admin.ValidateRewriteOperation(operation) == nil
}

func unmarshalOperations(encoded []byte) ([]rewrite.RewriteOperation, error) {
	var persisted []persistedOperation
	if err := json.Unmarshal(encoded, &persisted); err != nil {
		return nil, fmt.Errorf("unmarshal rewrite operations: %w", err)
	}
	operations := make([]rewrite.RewriteOperation, len(persisted))
	for index, operation := range persisted {
		operations[index] = rewrite.RewriteOperation{Op: operation.Op, Path: operation.Path, Value: operation.Value}
	}
	return operations, nil
}

func nullString(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}

const ruleFields = `id, route_id, name, enabled, priority, match_method, match_name, operations, version, created_at, updated_at`
const createRuleSQL = `INSERT INTO rewrite_rules (id, route_id, name, enabled, priority, match_method, match_name, operations) VALUES ($1, $2, btrim($3), $4, $5, $6, $7, $8) RETURNING ` + ruleFields
const getRuleSQL = `SELECT ` + ruleFields + ` FROM rewrite_rules WHERE route_id = $1 AND id = $2`
const listRulesSQL = `SELECT ` + ruleFields + ` FROM rewrite_rules WHERE route_id = $1 ORDER BY priority ASC, created_at ASC, id ASC`
const listEnabledRulesSQL = `SELECT ` + ruleFields + ` FROM rewrite_rules WHERE route_id = $1 AND enabled = TRUE ORDER BY priority ASC, created_at ASC, id ASC`
const updateRuleSQL = `UPDATE rewrite_rules SET name = btrim($3), enabled = $4, priority = $5, match_method = $6, match_name = $7, operations = $8, version = version + 1, updated_at = now() WHERE id = $1 AND route_id = $2 AND version = $9 RETURNING ` + ruleFields
const deleteRuleSQL = `DELETE FROM rewrite_rules WHERE route_id = $1 AND id = $2 AND version = $3`
