CREATE TABLE wallets
(
    id varchar(255) NOT NULL UNIQUE,
    balance integer NOT NULL DEFAULT 100.0 
);

CREATE TABLE transactions
(
    id SERIAL NOT NULL UNIQUE,
    "from" varchar(255) NOT NULL,
    "to" varchar(255) NOT NULL,
    "amount" float NOT NULL,
    "status" varchar(255) NOT NULL
);