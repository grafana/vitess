package sqlparser

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSingleTableDeleteAlias(t *testing.T) {
	stmt, err := Parse("delete from permission as p where p.scope = ?")
	require.NoError(t, err)
	deleteStmt := stmt.(*Delete)
	require.Equal(t, "delete from permission as p where p.scope = :v1", String(deleteStmt))
	require.Len(t, deleteStmt.TableExprs, 1)
	table := deleteStmt.TableExprs[0].(*AliasedTableExpr)
	require.Equal(t, TableName{Name: NewTableIdent("permission")}, table.Expr)
	require.Equal(t, "p", table.As.String())
	require.Equal(t, AuthInformation{
		AuthType:    AuthType_DELETE,
		TargetType:  AuthTargetType_SingleTableIdentifier,
		TargetNames: []string{"", "permission"},
	}, table.Auth)
}

func TestSingleTableDeleteAliasBeforePartition(t *testing.T) {
	for _, query := range []string{
		"delete from iam.permission as p partition (p0) where p.scope = ?",
		"delete from iam.permission p partition (p0) where p.scope = ?",
	} {
		t.Run(query, func(t *testing.T) {
			stmt, err := Parse(query)
			require.NoError(t, err)
			deleteStmt := stmt.(*Delete)
			require.Equal(t, "delete from iam.permission as p partition (p0) where p.scope = :v1", String(stmt))
			table := deleteStmt.TableExprs[0].(*AliasedTableExpr)
			require.Equal(t, TableName{DbQualifier: NewTableIdent("iam"), Name: NewTableIdent("permission")}, table.Expr)
			require.Equal(t, []string{"iam", "permission"}, table.Auth.TargetNames)
			require.Equal(t, AuthTargetType_SingleTableIdentifier, table.Auth.TargetType)
			require.Equal(t, AuthType_DELETE, table.Auth.AuthType)
			require.Equal(t, Partitions{NewColIdent("p0")}, deleteStmt.Partitions)

			var visited []string
			require.NoError(t, Walk(func(node SQLNode) (bool, error) {
				if name, ok := node.(TableName); ok {
					visited = append(visited, name.String())
				}
				return true, nil
			}, stmt))
			require.Contains(t, visited, "iam.permission")

			reparsed, err := Parse(String(stmt))
			require.NoError(t, err)
			require.Equal(t, String(stmt), String(reparsed))
		})
	}
}

func TestDeleteAliasKeepsOtherDeleteForms(t *testing.T) {
	for _, query := range []string{
		"delete from permission where scope = ?",
		"delete from permission partition (p0) where scope = ?",
		"delete p from permission as p where p.scope = ?",
		"delete from p using permission as p where p.scope = ?",
		"delete from p, q using permission as p join other as q on p.id = q.id",
	} {
		t.Run(query, func(t *testing.T) {
			stmt, err := Parse(query)
			require.NoError(t, err)
			_, err = Parse(String(stmt))
			require.NoError(t, err)
		})
	}
}

func TestSingleTableDeleteRejectsAliasAfterPartition(t *testing.T) {
	_, err := Parse("delete from iam.permission partition (p0) as p where p.scope = ?")
	require.Error(t, err)
}
