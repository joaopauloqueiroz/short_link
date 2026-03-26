package database

import (
	"fmt"

	"github.com/gocql/gocql"
)

type Cassandra struct {
	Session *gocql.Session
}

func NewCassandra(host string, port int, keyspace string) (*Cassandra, error) {
	cluster := gocql.NewCluster(host)
	cluster.Port = port
	cluster.Keyspace = keyspace
	cluster.Consistency = gocql.Quorum

	session, err := cluster.CreateSession()

	if err != nil {
		return nil, fmt.Errorf("failed to connect to cassandra database: %w", err)
	}

	return &Cassandra{Session: session}, nil
}

func (c *Cassandra) Close() {
	c.Session.Close()
}
