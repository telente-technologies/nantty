"use client";

import { useState } from "react";

import { Button } from "@/components/ui/button";
import { InlineError } from "@/components/ui/feedback";
import { CheckboxField, SelectField, TextAreaField, TextField } from "@/components/ui/formFields";
import { ModalDialog } from "@/components/ui/modalDialog";
import { useAdminMutation } from "@/hooks/useAdminMutation.hook";
import { saveCoinPackPriceRow } from "@/services/pricingApi.service";
import type { CoinPackPriceRow } from "@/types/regionalPricing.type";

import { MoneyAmountField } from "../shared/configurationFields";
import styles from "./regionalPricing.module.css";

const platforms = [
  { value: "web", label: "Web checkout" },
  { value: "ios", label: "iOS (App Store)" },
  { value: "android", label: "Android (Google Play)" },
];
const currencies = ["NGN", "GHS", "KES", "ZAR", "GBP", "EUR", "USD"].map((value) => ({ value, label: value }));

export function CreateCoinPackDialog({ platform, onClose, onSaved }: {
  readonly platform: string;
  readonly onClose: () => void;
  readonly onSaved: () => void;
}) {
  const [id, setId] = useState("");
  const [name, setName] = useState("");
  const [channel, setChannel] = useState<CoinPackPriceRow["clientPlatform"]>(platform === "ios" || platform === "android" ? platform : "web");
  const [coins, setCoins] = useState("");
  const [product, setProduct] = useState("");
  const [currency, setCurrency] = useState("NGN");
  const [amount, setAmount] = useState(0);
  const [active, setActive] = useState(false);
  const [reason, setReason] = useState("");
  const save = useAdminMutation((row: CoinPackPriceRow) => saveCoinPackPriceRow(row, reason, true));
  const quantity = Number(coins);
  const valid = /^[a-z0-9-]{2,60}$/.test(id) && name.trim().length > 0 && name.trim().length <= 80 &&
    Number.isSafeInteger(quantity) && quantity > 0 && quantity <= 100_000_000 && amount > 0 &&
    (channel === "web" || (product.trim().length > 0 && product.trim().length <= 200)) && reason.trim().length >= 5;
  const submit = async () => {
    if (!valid) return;
    const saved = await save.run({
      id, name: name.trim(), clientPlatform: channel, coins: quantity, bonusCoins: 0,
      prices: { [currency]: amount }, countryPrices: {}, storeProductId: channel === "web" ? "" : product.trim(),
      active, sortOrder: 100,
    });
    if (saved) onSaved();
  };
  return (
    <ModalDialog intent="coins" isOpen width="wide" title="Create coin pack"
      description="Use a new store product ID for each coin amount. Configure storefront pricing in the store console as well."
      onClose={onClose}
      footer={<><Button variant="ghost" onClick={onClose}>Cancel</Button><Button variant="primary" isBusy={save.isRunning} disabled={!valid} onClick={() => void submit()}>Create pack</Button></>}
    >
      <div className={styles.fieldGrid}>
        <TextField label="Package ID" value={id} maxLength={60} onChange={(event) => setId(event.target.value)} />
        <TextField label="Name" value={name} maxLength={80} onChange={(event) => setName(event.target.value)} />
        <SelectField label="Purchase channel" value={channel} options={platforms} onChange={(event) => setChannel(event.target.value as CoinPackPriceRow["clientPlatform"])} />
        <TextField label="Coins" type="number" min={1} max={100_000_000} step={1} value={coins} onChange={(event) => setCoins(event.target.value)} />
        {channel !== "web" ? <TextField label="Store product ID" value={product} maxLength={200} onChange={(event) => setProduct(event.target.value)} /> : null}
        <SelectField label="Currency" value={currency} options={currencies} onChange={(event) => { setCurrency(event.target.value); setAmount(0); }} />
        <MoneyAmountField key={currency} label="Price" currency={currency} money={amount ? { currency, amountMinor: amount } : null} onChange={(money) => setAmount(money?.amountMinor ?? 0)} />
      </div>
      <CheckboxField label="Available for purchase" checked={active} onChange={(event) => setActive(event.target.checked)} />
      <TextAreaField label="Reason for the change" value={reason} maxLength={300} onChange={(event) => setReason(event.target.value)} />
      {save.errorMessage ? <InlineError message={save.errorMessage} /> : null}
    </ModalDialog>
  );
}
