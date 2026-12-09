-- Migration DOWN: 000016_add_midtrans_qris_columns
DROP INDEX idx_tagihan_midtrans_order ON tagihan;

ALTER TABLE tagihan
  DROP COLUMN qris_expired_at,
  DROP COLUMN qris_string,
  DROP COLUMN qris_url,
  DROP COLUMN midtrans_transaction_id,
  DROP COLUMN midtrans_order_id;
