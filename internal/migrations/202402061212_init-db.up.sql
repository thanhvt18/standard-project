create table account
(
    id                    int unsigned auto_increment
        primary key,
    customer_id           int                          not null,
    customer_code         varchar(255) charset utf8mb4 not null,
    customer_name         varchar(255) charset utf8mb4 null,
    onboard_customer_name varchar(255)                 null,
    customer_phone        varchar(50) charset utf8mb4  null,
    partner_id            int unsigned                 null,
    partner_name          varchar(255)                 null,
    status                tinyint(1)                   not null,
    created_at            timestamp                    not null,
    created_by            varchar(100) charset utf8mb4 not null,
    updated_at            timestamp                    not null,
    updated_by            varchar(100) charset utf8mb4 not null,
    avatar                varchar(500)                 null,
    properties            json                         null,
    constraint unique_customer_code
        unique (customer_code)
);

