create table docs (
  collection text    not null,
  id         text    not null,
  data       text    not null,
  owner      text,
  created_at text    not null,
  updated_at text    not null,
  version    integer not null,
  primary key (collection, id)
);

create table changes (
  seq          integer primary key autoincrement,
  collection   text not null,
  doc_id       text not null,
  op           text not null,
  patch        text,
  actor        text,
  client_op_id text,
  at           text not null
);
create index changes_doc on changes(collection, doc_id, seq);
