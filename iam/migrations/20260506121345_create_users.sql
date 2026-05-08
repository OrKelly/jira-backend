-- +goose Up
CREATE TABLE users (
                       id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
                       email VARCHAR(255) UNIQUE NOT NULL,
                       first_name VARCHAR(255) NOT NULL,
                       last_name VARCHAR(255) NOT NULL,
                       patronymic VARCHAR(255),
                       password_hash TEXT NOT NULL,
                       created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
                       updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);
CREATE TABLE notification_methods (
                                      id BIGSERIAL PRIMARY KEY,
                                      user_uuid UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
                                      provider VARCHAR(50) NOT NULL,
                                      source VARCHAR(255) NOT NULL
);
CREATE INDEX idx_users_email ON users(email);
CREATE INDEX idx_notification_methods_user_id ON notification_methods(user_uuid);
CREATE INDEX idx_notification_methods_provider ON notification_methods(provider);

-- +goose Down
DROP INDEX IF EXISTS idx_users_email;
DROP INDEX IF EXISTS idx_notification_methods_provider;
DROP INDEX IF EXISTS idx_notification_methods_user_uuid;

DROP TABLE IF EXISTS users;

DROP TABLE IF EXISTS notification_methods;