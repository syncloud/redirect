delete from action where action_type_id = 3;
alter table `action` drop column `email`;
delete from action_type where id = 3;
