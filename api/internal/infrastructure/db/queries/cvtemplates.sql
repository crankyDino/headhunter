-- name: CreateCVTemplate :one
insert into cv_templates (user_id, name, template_type, storage_path)
values ($1, $2, $3, $4)
returning *;

-- name: ListCVTemplates :many
select * from cv_templates where user_id = $1 order by created_at desc;

-- name: GetCVTemplate :one
select * from cv_templates where user_id = $1 and id = $2;

-- name: DeleteCVTemplate :execrows
delete from cv_templates where user_id = $1 and id = $2;
