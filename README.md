Instructions:

- Create a database called eventsdb
- Create the table

CREATE TABLE events (
    id UUID PRIMARY KEY,
    title VARCHAR(100) NOT NULL,
    description TEXT,
    start_time TIMESTAMPTZ NOT NULL,
    end_time TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP
);

- Execute the project go run main.go -pg-conn={connectionString}

    





