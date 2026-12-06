alter table `domain` add column `os_upgrade` boolean not null default 0;
alter table `domain` drop column `os_upgrade_target`;
