-- Migration UP: 000016_add_midtrans_qris_columns
ALTER TABLE tagihan
  ADD COLUMN midtrans_order_id VARCHAR(80) NULL AFTER email_terkirim,
  ADD COLUMN midtrans_transaction_id VARCHAR(100) NULL AFTER midtrans_order_id,
  ADD COLUMN qris_url TEXT NULL AFTER midtrans_transaction_id,
  ADD COLUMN qris_string TEXT NULL AFTER qris_url,
  ADD COLUMN qris_expired_at DATETIME NULL AFTER qris_string;

CREATE UNIQUE INDEX idx_tagihan_midtrans_order ON tagihan(midtrans_order_id);
