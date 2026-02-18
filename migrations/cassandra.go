package migrations

import "github.com/gocql/gocql"

var cassandraMigrations = []string{
	`CREATE KEYSPACE IF NOT EXISTS shorter_link 
	 WITH replication = {'class': 'SimpleStrategy', 'replication_factor': 1}`,

	`CREATE TABLE IF NOT EXISTS shorter_link.urls (
		short_code TEXT PRIMARY KEY,
		original_url TEXT,
		created_at TIMESTAMP
	)`,

	`CREATE TABLE IF NOT EXISTS shorter_link.clicks (
		short_code TEXT,
		clicked_at TIMESTAMP,
		ip_address TEXT,
		user_agent TEXT,
		referer TEXT,
		language TEXT,
		country TEXT,
		PRIMARY KEY (short_code, clicked_at)
	) WITH CLUSTERING ORDER BY (clicked_at DESC)`,
}

func RunCassandraMigrations(host string, port int) error {
	cluster := gocql.NewCluster(host)
	cluster.Port = port
	cluster.Consistency = gocql.All

	session, err := cluster.CreateSession()
	if err != nil {
		return err
	}
	defer session.Close()

	for _, migration := range cassandraMigrations {
		if err := session.Query(migration).Exec(); err != nil {
			return err
		}
	}

	return nil
}
