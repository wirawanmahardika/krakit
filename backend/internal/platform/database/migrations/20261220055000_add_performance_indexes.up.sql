CREATE INDEX IF NOT EXISTS idx_users_username ON users (username);
CREATE INDEX IF NOT EXISTS idx_users_created_at_id ON users (created_at DESC, id DESC);
CREATE INDEX IF NOT EXISTS idx_steps_id_user_created_at ON steps (id_user, created_at, id);
CREATE INDEX IF NOT EXISTS idx_steps_created_at_id ON steps (created_at DESC, id DESC);
CREATE INDEX IF NOT EXISTS idx_tutorials_id_step_created_at ON tutorials (id_step, created_at, id);
CREATE INDEX IF NOT EXISTS idx_tutorials_created_at_id ON tutorials (created_at DESC, id DESC);
CREATE INDEX IF NOT EXISTS idx_tutorial_tambahans_id_tutorial_created_at ON tutorial_tambahans (id_tutorial, created_at);
