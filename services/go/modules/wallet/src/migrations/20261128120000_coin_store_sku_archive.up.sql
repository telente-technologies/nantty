CREATE TABLE coin_store_sku_archive (
  platform varchar NOT NULL CHECK (platform IN ('ios', 'android')),
  product_id varchar(200) NOT NULL CHECK (product_id <> ''),
  package_id varchar(60) NOT NULL,
  coins bigint NOT NULL CHECK (coins > 0),
  bonus_coins bigint NOT NULL CHECK (bonus_coins >= 0),
  PRIMARY KEY (platform, product_id)
);

-- Fail migration on ambiguous historical mappings rather than credit the wrong amount.
INSERT INTO coin_store_sku_archive (platform, product_id, package_id, coins, bonus_coins)
SELECT client_platform, store_product_id, id, coins, bonus_coins
FROM coin_packages
WHERE purchase_channel = 'store_iap' AND client_platform IN ('ios', 'android') AND store_product_id <> '';

CREATE FUNCTION archive_coin_store_sku() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE
  affected bigint;
BEGIN
  IF NEW.purchase_channel = 'store_iap' AND NEW.client_platform IN ('ios', 'android') AND NEW.store_product_id <> '' THEN
    EXECUTE format(
      'INSERT INTO %1$I.coin_store_sku_archive (platform, product_id, package_id, coins, bonus_coins)
       VALUES ($1, $2, $3, $4, $5)
       ON CONFLICT (platform, product_id) DO UPDATE
         SET product_id = EXCLUDED.product_id
         WHERE coin_store_sku_archive.package_id = EXCLUDED.package_id
           AND coin_store_sku_archive.coins = EXCLUDED.coins
           AND coin_store_sku_archive.bonus_coins = EXCLUDED.bonus_coins', TG_TABLE_SCHEMA
    ) USING NEW.client_platform, NEW.store_product_id, NEW.id, NEW.coins, NEW.bonus_coins;
    GET DIAGNOSTICS affected = ROW_COUNT;
    IF affected = 0 THEN
      RAISE EXCEPTION 'Store SKU identity and coin amount cannot be changed';
    END IF;
  END IF;
  RETURN NEW;
END;
$$;

-- Retain the old mapping on deletion or SKU changes. The initial insert above
-- and this trigger cover both existing and newly created packages.
CREATE TRIGGER coin_package_archive_store_sku
AFTER INSERT OR UPDATE ON coin_packages
FOR EACH ROW EXECUTE FUNCTION archive_coin_store_sku();
