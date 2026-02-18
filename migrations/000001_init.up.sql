CREATE TABLE users_subscriptions (
    service_name VARCHAR (100) NOT NULL,
    price INTEGER NOT NULL,
    user_id VARCHAR (36) NOT NULL,
    srart_date DATE NOT NULL,
    stop_date DATE
);