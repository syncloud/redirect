alter table `domain` add column `os` varchar(50) null;
alter table `domain` add column `os_upgrade` boolean not null default 0;
