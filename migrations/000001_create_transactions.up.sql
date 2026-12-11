CREATE TABLE transactions (
  id BIGSERIAL PRIMARY KEY,

  chain_id BIGINT NOT NULL,
  transaction_hash VARCHAR(66) NOT NULL,

  block_number BIGINT NOT NULL,

  from_address VARCHAR(42) NOT NULL,
  to_address VARCHAR(42),

  value NUMERIC(78, 0) NOT NULL,

  gas_used BIGINT NOT NULL,
  effective_gas_price NUMERIC(78, 0) NOT NULL,

  status SMALLINT NOT NULL,

  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),

  CONSTRAINT uq_transactions_chain_hash
    UNIQUE (chain_id, transaction_hash),

  CONSTRAINT chk_transactions_chain_id
    CHECK (chain_id > 0),

  CONSTRAINT chk_transactions_block_number
    CHECK (block_number >= 0),

  CONSTRAINT chk_transactions_value
    CHECK (value >= 0),

  CONSTRAINT chk_transactions_gas_used
    CHECK (gas_used >= 0),

  CONSTRAINT chk_transactions_effective_gas_price
    CHECK(effective_gas_price >= 0),

  CONSTRAINT chk_transactions_status
    CHECK(status IN (0, 1))
);

CREATE INDEX idx_transactions_block_number
  ON transactions (chain_id, block_number);
