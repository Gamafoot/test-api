-- +goose Up
CREATE TABLE IF NOT EXISTS departments (
    id BIGSERIAL PRIMARY KEY,
    name TEXT NOT NULL,
    parent_id BIGINT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT fk_departments_parent
        FOREIGN KEY (parent_id)
        REFERENCES departments (id)
        ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS employes (
    id BIGSERIAL PRIMARY KEY,
    department_id BIGINT NOT NULL,
    fullname TEXT NOT NULL,
    position TEXT NOT NULL,
    hired_at TIMESTAMPTZ NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT fk_employes_department
        FOREIGN KEY (department_id)
        REFERENCES departments (id)
        ON DELETE CASCADE
);


-- +goose Down
DROP TABLE IF EXISTS employes;
DROP TABLE IF EXISTS departments;
