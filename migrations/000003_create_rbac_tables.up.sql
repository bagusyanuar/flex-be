CREATE TABLE IF NOT EXISTS roles (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    code VARCHAR(50) NOT NULL,
    name VARCHAR(100) NOT NULL,
    description TEXT NULL,
    is_system BOOLEAN NOT NULL DEFAULT FALSE,
    status VARCHAR(20) NOT NULL DEFAULT 'ACTIVE',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ NULL
);

CREATE UNIQUE INDEX IF NOT EXISTS uq_roles_code_active
    ON roles (UPPER(code))
    WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_roles_status ON roles (status);
CREATE INDEX IF NOT EXISTS idx_roles_deleted_at ON roles (deleted_at);

CREATE TABLE IF NOT EXISTS permissions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    code VARCHAR(100) NOT NULL UNIQUE,
    module VARCHAR(50) NOT NULL,
    name VARCHAR(150) NOT NULL,
    description TEXT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_permissions_module ON permissions (module);

CREATE TABLE IF NOT EXISTS role_permissions (
    role_id UUID NOT NULL REFERENCES roles(id) ON DELETE CASCADE,
    permission_id UUID NOT NULL REFERENCES permissions(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (role_id, permission_id)
);

CREATE TABLE IF NOT EXISTS user_roles (
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    role_id UUID NOT NULL REFERENCES roles(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (user_id, role_id)
);

CREATE INDEX IF NOT EXISTS idx_user_roles_role_id ON user_roles (role_id);

-- Seed built-in ADMINISTRATOR system role (open-all bypass)
INSERT INTO roles (code, name, description, is_system, status)
VALUES ('ADMINISTRATOR', 'Administrator', 'Built-in superadmin role with full access to all features', TRUE, 'ACTIVE')
ON CONFLICT DO NOTHING;

-- Seed initial permissions for user and rbac modules
INSERT INTO permissions (code, module, name, description) VALUES
    ('user.view', 'user', 'Lihat Pengguna', 'Melihat daftar dan detail pengguna'),
    ('user.create', 'user', 'Tambah Pengguna', 'Membuat akun pengguna baru'),
    ('user.update', 'user', 'Ubah Pengguna', 'Mengubah data pengguna, status, dan role'),
    ('user.reset_password', 'user', 'Reset Password Pengguna', 'Mereset password akun pengguna lain'),
    ('user.delete', 'user', 'Hapus Pengguna', 'Menghapus akun pengguna'),
    ('rbac.view', 'rbac', 'Lihat Role & Permission', 'Melihat daftar role dan permission'),
    ('rbac.create', 'rbac', 'Tambah Role', 'Membuat role baru'),
    ('rbac.update', 'rbac', 'Ubah Role & Checklist Permission', 'Mengubah data role dan checklist permission'),
    ('rbac.delete', 'rbac', 'Hapus Role', 'Menghapus role non-sistem')
ON CONFLICT (code) DO NOTHING;
