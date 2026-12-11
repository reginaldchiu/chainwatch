CREATE TABLE wallets (
  id BIGSERIAL PRIMARY KEY,

  chain_id BIGINT NOT NULL,
  address VARCHAR(42) NOT NULL,

  initial_balance NUMERIC(78, 0) NOT NULL,
  start_block BIGINT NOT NULL,

  balance NUMERIC(78, 0) NOT NULL,

  updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),

  CONSTRAINT uq_wallets_chain_address
    UNIQUE (chain_id, address),

  CONSTRAINT chk_wallets_chain_id
    CHECK (chain_id > 0),

  CONSTRAINT chk_wallets_initial_balance
    CHECK (initial_balance >= 0),

  CONSTRAINT chk_wallets_start_block
    CHECK (start_block >= 0)
);
