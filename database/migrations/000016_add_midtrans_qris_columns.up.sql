-- Migration UP: 000016_add_midtrans_qris_columns
ALTER TABLE tagihan
  ADD COLUMN midtrans_order_id VARCHAR(80) NULL,
  ADD COLUMN midtrans_transaction_id VARCHAR(100) NULL,
  ADD COLUMN qris_url TEXT NULL,
  ADD COLUMN qris_string TEXT NULL,
  ADD COLUMN qris_expired_at DATETIME NULL;

CREATE UNIQUE INDEX idx_tagihan_midtrans_order ON tagihan(midtrans_order_id);
