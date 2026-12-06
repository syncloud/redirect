alter table `domain` add column `os_upgrade_target` varchar(50) null;
alter table `domain` drop column `os_upgrade`;
