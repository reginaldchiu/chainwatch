CREATE TABLE scanner_checkpoints (
  chain_id BIGINT PRIMARY KEY,

  block_number BIGINT NOT NULL,

  updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),

  CONSTRAINT chk_scanner_checkpoints_chain_id
    CHECK (chain_id > 0),

  CONSTRAINT chk_scanner_checkpoints_block_number
    CHECK (block_number >= 0)
);
