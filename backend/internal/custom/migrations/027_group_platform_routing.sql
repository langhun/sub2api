CREATE TABLE IF NOT EXISTS custom_group_platform_routing (
    group_id BIGINT PRIMARY KEY REFERENCES groups(id) ON DELETE CASCADE
);
