-- Esquema SQL para códigos QR dinámicos en Supabase (PostgreSQL)
-- Ejecuta este script en el "SQL Editor" de tu proyecto en Supabase.

create table if not exists public.dynamic_qrs (
    slug text primary key,
    title text not null default '',
    content_type text not null check (content_type in ('link', 'file')),
    target_url text not null,
    storage_object text not null default '',
    edit_token_hash text not null,
    -- Columna reservada por si en el futuro se incorpora autenticación opcional de usuarios:
    -- user_id uuid references auth.users(id) on delete set null,
    created_at timestamptz not null default now(),
    updated_at timestamptz not null default now()
);

-- Activamos Row Level Security (RLS) sin políticas públicas para que la tabla
-- nunca sea accesible directamente desde el navegador con la anon key:
-- únicamente el backend en Go (usando SUPABASE_SERVICE_ROLE_KEY) puede leer y escribir.
alter table public.dynamic_qrs enable row level security;
