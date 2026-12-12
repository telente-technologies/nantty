export interface StoreOwnerDirectory {
  ownerAccountId(storeId: string): Promise<string | null>;
}
