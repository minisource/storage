-- +migrate Up
-- Storage Service Database Migrations

-- Enable UUID extension
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- Create files table
CREATE TABLE IF NOT EXISTS files (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id UUID NOT NULL,
    folder_id UUID,
    name VARCHAR(255) NOT NULL,
    original_name VARCHAR(255) NOT NULL,
    path VARCHAR(1024) NOT NULL,
    mime_type VARCHAR(127) NOT NULL,
    size BIGINT NOT NULL DEFAULT 0,
    hash VARCHAR(64),
    storage_provider VARCHAR(50) NOT NULL DEFAULT 'default',
    storage_key VARCHAR(512) NOT NULL,
    is_public BOOLEAN NOT NULL DEFAULT FALSE,
    metadata JSONB DEFAULT '{}',
    tags TEXT[] DEFAULT '{}',
    version INT NOT NULL DEFAULT 1,
    version_of UUID,
    downloads BIGINT NOT NULL DEFAULT 0,
    created_by UUID NOT NULL,
    updated_by UUID,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP WITH TIME ZONE
);

CREATE INDEX idx_files_tenant_id ON files(tenant_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_files_folder_id ON files(folder_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_files_name ON files(name) WHERE deleted_at IS NULL;
CREATE INDEX idx_files_mime_type ON files(mime_type) WHERE deleted_at IS NULL;
CREATE INDEX idx_files_hash ON files(hash) WHERE deleted_at IS NULL;
CREATE INDEX idx_files_created_at ON files(created_at) WHERE deleted_at IS NULL;
CREATE INDEX idx_files_created_by ON files(created_by) WHERE deleted_at IS NULL;

-- Create folders table
CREATE TABLE IF NOT EXISTS folders (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id UUID NOT NULL,
    parent_id UUID,
    name VARCHAR(255) NOT NULL,
    path VARCHAR(1024) NOT NULL,
    description TEXT,
    created_by UUID NOT NULL,
    updated_by UUID,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP WITH TIME ZONE,
    CONSTRAINT fk_folders_parent FOREIGN KEY (parent_id) REFERENCES folders(id) ON DELETE CASCADE
);

CREATE INDEX idx_folders_tenant_id ON folders(tenant_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_folders_parent_id ON folders(parent_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_folders_path ON folders(path) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX idx_folders_unique_name ON folders(tenant_id, parent_id, name) WHERE deleted_at IS NULL;

-- Add foreign key for files.folder_id
ALTER TABLE files ADD CONSTRAINT fk_files_folder FOREIGN KEY (folder_id) REFERENCES folders(id) ON DELETE SET NULL;

-- Create file_shares table
CREATE TABLE IF NOT EXISTS file_shares (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    file_id UUID NOT NULL,
    token VARCHAR(64) NOT NULL UNIQUE,
    password VARCHAR(255),
    expires_at TIMESTAMP WITH TIME ZONE,
    max_downloads INT,
    download_count INT NOT NULL DEFAULT 0,
    allow_preview BOOLEAN NOT NULL DEFAULT TRUE,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_by UUID NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP WITH TIME ZONE,
    CONSTRAINT fk_file_shares_file FOREIGN KEY (file_id) REFERENCES files(id) ON DELETE CASCADE
);

CREATE INDEX idx_file_shares_file_id ON file_shares(file_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_file_shares_token ON file_shares(token) WHERE deleted_at IS NULL AND is_active = TRUE;
CREATE INDEX idx_file_shares_created_by ON file_shares(created_by) WHERE deleted_at IS NULL;

-- Create thumbnails table
CREATE TABLE IF NOT EXISTS thumbnails (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    file_id UUID NOT NULL,
    width INT NOT NULL,
    height INT NOT NULL,
    size BIGINT NOT NULL DEFAULT 0,
    format VARCHAR(20) NOT NULL,
    storage_key VARCHAR(512) NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP WITH TIME ZONE,
    CONSTRAINT fk_thumbnails_file FOREIGN KEY (file_id) REFERENCES files(id) ON DELETE CASCADE
);

CREATE INDEX idx_thumbnails_file_id ON thumbnails(file_id) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX idx_thumbnails_unique ON thumbnails(file_id, width, height) WHERE deleted_at IS NULL;

-- Create upload_sessions table
CREATE TABLE IF NOT EXISTS upload_sessions (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id UUID NOT NULL,
    file_name VARCHAR(255) NOT NULL,
    mime_type VARCHAR(127) NOT NULL,
    total_size BIGINT NOT NULL,
    chunk_size BIGINT NOT NULL,
    total_chunks INT NOT NULL,
    uploaded_chunks INT[] DEFAULT '{}',
    folder_id UUID,
    status VARCHAR(20) NOT NULL DEFAULT 'pending',
    storage_key VARCHAR(512),
    upload_id VARCHAR(255),
    uploaded_by UUID NOT NULL,
    expires_at TIMESTAMP WITH TIME ZONE NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP WITH TIME ZONE,
    CONSTRAINT fk_upload_sessions_folder FOREIGN KEY (folder_id) REFERENCES folders(id) ON DELETE SET NULL
);

CREATE INDEX idx_upload_sessions_tenant_id ON upload_sessions(tenant_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_upload_sessions_status ON upload_sessions(status) WHERE deleted_at IS NULL;
CREATE INDEX idx_upload_sessions_uploaded_by ON upload_sessions(uploaded_by) WHERE deleted_at IS NULL;
CREATE INDEX idx_upload_sessions_expires_at ON upload_sessions(expires_at) WHERE deleted_at IS NULL AND status = 'pending';

-- Create storage_providers table
CREATE TABLE IF NOT EXISTS storage_providers (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id UUID NOT NULL,
    name VARCHAR(50) NOT NULL,
    type VARCHAR(20) NOT NULL,
    config JSONB DEFAULT '{}',
    is_default BOOLEAN NOT NULL DEFAULT FALSE,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    usage_bytes BIGINT NOT NULL DEFAULT 0,
    quota_bytes BIGINT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP WITH TIME ZONE
);

CREATE INDEX idx_storage_providers_tenant_id ON storage_providers(tenant_id) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX idx_storage_providers_unique_name ON storage_providers(tenant_id, name) WHERE deleted_at IS NULL;

-- Create settings table
CREATE TABLE IF NOT EXISTS settings (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id UUID NOT NULL,
    key VARCHAR(100) NOT NULL,
    value TEXT NOT NULL,
    type VARCHAR(20) NOT NULL DEFAULT 'string',
    description TEXT,
    is_secret BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP WITH TIME ZONE
);

CREATE INDEX idx_settings_tenant_id ON settings(tenant_id) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX idx_settings_unique_key ON settings(tenant_id, key) WHERE deleted_at IS NULL;
CREATE INDEX idx_settings_key_prefix ON settings(key varchar_pattern_ops) WHERE deleted_at IS NULL;

-- Create storage_usage table
CREATE TABLE IF NOT EXISTS storage_usages (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id UUID NOT NULL UNIQUE,
    total_bytes BIGINT NOT NULL DEFAULT 0,
    file_count BIGINT NOT NULL DEFAULT 0,
    folder_count BIGINT NOT NULL DEFAULT 0,
    quota_bytes BIGINT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE UNIQUE INDEX idx_storage_usage_tenant_id ON storage_usages(tenant_id);

-- +migrate Down
DROP TABLE IF EXISTS storage_usages;
DROP TABLE IF EXISTS settings;
DROP TABLE IF EXISTS storage_providers;
DROP TABLE IF EXISTS upload_sessions;
DROP TABLE IF EXISTS thumbnails;
DROP TABLE IF EXISTS file_shares;
DROP TABLE IF EXISTS files;
DROP TABLE IF EXISTS folders;
