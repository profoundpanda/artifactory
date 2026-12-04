create table users (
  id          text primary key,
  email       text not null unique collate nocase,
  name        text not null default '',
  avatar_url  text not null default '',
  role        text not null check (role in ('admin', 'member')),
  created_at  text not null,
  disabled_at text
);

create table identities (
  provider text not null,
  subject  text not null,
  user_id  text not null references users(id) on delete cascade,
  primary key (provider, subject)
);

create table sessions (
  token_hash text primary key,
  user_id    text not null references users(id) on delete cascade,
  created_at text not null,
  expires_at text not null
);
create index sessions_user on sessions(user_id);

create table invites (
  email      text primary key collate nocase,
  role       text not null check (role in ('admin', 'member')),
  invited_by text references users(id) on delete set null,
  created_at text not null
);

create table settings (
  key   text primary key,
  value text not null
);

create table artifacts (
  id                 text primary key,
  slug               text not null unique,
  title              text not null,
  description        text not null default '',
  kind               text not null default '',
  owner_id           text not null references users(id),
  access             text not null check (access in ('private', 'public', 'public_password', 'internal_view', 'internal_write')),
  password_hash      text not null default '',
  password_sealed    text not null default '',
  current_version_id text,
  created_at         text not null,
  updated_at         text not null,
  deleted_at         text
);
create index artifacts_owner on artifacts(owner_id);
create index artifacts_updated on artifacts(updated_at);

create table tags (
  name       text primary key,
  created_at text not null
);

create table artifact_tags (
  artifact_id text not null references artifacts(id) on delete cascade,
  tag         text not null references tags(name) on update cascade on delete cascade,
  primary key (artifact_id, tag)
);
create index artifact_tags_tag on artifact_tags(tag);

create table versions (
  id          text primary key,
  artifact_id text not null references artifacts(id) on delete cascade,
  number      integer not null,
  kind        text not null,
  manifest    text not null,
  data_config text,
  message     text not null default '',
  created_by  text references users(id) on delete set null,
  created_at  text not null,
  updated_at  text not null,
  unique (artifact_id, number)
);

create table revisions (
  id          text primary key,
  version_id  text not null references versions(id) on delete cascade,
  kind        text not null,
  manifest    text not null,
  data_config text,
  replaced_by text references users(id) on delete set null,
  replaced_at text not null
);
create index revisions_version on revisions(version_id);

create table blob_refs (
  artifact_id text not null references artifacts(id) on delete cascade,
  hash        text not null,
  size        integer not null,
  primary key (artifact_id, hash)
);
create index blob_refs_hash on blob_refs(hash);

create table api_keys (
  id           text primary key,
  user_id      text not null references users(id) on delete cascade,
  label        text not null,
  prefix       text not null,
  key_hash     text not null unique,
  created_at   text not null,
  last_used_at text,
  expires_at   text
);
create index api_keys_user on api_keys(user_id);

create table oauth_clients (
  id            text primary key,
  secret_hash   text not null default '',
  name          text not null,
  redirect_uris text not null,
  created_at    text not null
);

create table oauth_codes (
  code_hash      text primary key,
  client_id      text not null references oauth_clients(id) on delete cascade,
  user_id        text not null references users(id) on delete cascade,
  redirect_uri   text not null,
  code_challenge text not null,
  resource       text not null default '',
  scope          text not null default '',
  expires_at     text not null
);

create table oauth_tokens (
  token_hash text primary key,
  kind       text not null check (kind in ('access', 'refresh')),
  client_id  text not null references oauth_clients(id) on delete cascade,
  user_id    text not null references users(id) on delete cascade,
  scope      text not null default '',
  resource   text not null default '',
  created_at text not null,
  expires_at text not null
);
create index oauth_tokens_user on oauth_tokens(user_id);

create table audit_log (
  id          integer primary key autoincrement,
  at          text not null,
  actor_id    text,
  actor_email text,
  action      text not null,
  target_type text,
  target_id   text,
  detail      text
);
create index audit_at on audit_log(at);
