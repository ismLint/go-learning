CREATE TABLE IF NOT EXISTS tasks (
	id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
	title VARCHAR(255) NOT NULL,
	status VARCHAR(20) NOT NULL DEFAULT 'todo',
	priority SMALLINT NOT NULL DEFAULT 2,

	CONSTRAINT task_status_check
		CHECK (status IN ('todo', 'in_progress', 'done')),
	CONSTRAINT task_priority_check
		CHECK (priority BETWEEN 1 AND 3)	
)