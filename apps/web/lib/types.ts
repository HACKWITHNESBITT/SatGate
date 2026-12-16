export type Site = {
  id: string;
  owner_id: string;
  name: string;
  sat_balance: number;
  domain?: string;
  amount_sats?: number;
};

export type Submission = {
  id: string;
  site_id: string;
  message: string;
  status: "verified" | "pending" | "failed";
  paid_sats: number;
  timestamp: string;
  sender_name?: string;
  sender_email?: string;
  body?: string;
  amount_sats?: number;
  form_id?: string;
};

export type SatGoForm = Site & {
  domain: string;
  amount_sats: number;
};

export type SatGoMessage = Submission & {
  sender_name: string;
  sender_email: string;
  body: string;
  amount_sats: number;
  form_id: string;
};

export type InvoiceResponse = {
  invoice_id?: string;
  message_id?: string;
  payment_hash: string;
  payment_request: string;
  amount_sats?: number;
  status?: "pending" | "paid" | "failed" | "expired";
  paid_at?: string | null;
};

export type InvoiceStatus = {
  status: "pending" | "paid" | "failed" | "expired";
  paid: boolean;
  paid_at?: string | null;
};
