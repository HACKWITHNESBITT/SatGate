const API_BASE_URL = (process.env.NEXT_PUBLIC_API_URL || "http://localhost:8080") + "/api";

export const API_URL = API_BASE_URL;

function getAuthHeaders() {
  const headers: Record<string, string> = {};
  if (typeof window !== "undefined") {
    const token = localStorage.getItem("satgo_token");
    if (token) {
      headers["Authorization"] = `Bearer ${token}`;
    } else {
      // In development / demo, fallback to a mock token to avoid setup friction
      headers["Authorization"] = "Bearer mock-owner-demo-user";
    }
  } else {
    headers["Authorization"] = "Bearer mock-owner-demo-user";
  }
  return headers;
}

export async function createInvoice(
  form_id: string,
  body: string,
  amount_sats: number,
  sender_name = "Guest",
  sender_email = "guest@example.com",
) {
  const response = await fetch(`${API_BASE_URL}/invoices`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ form_id, sender_name, sender_email, body, amount_sats }),
  });

  if (!response.ok) {
    throw new Error("Failed to create invoice");
  }

  const invoice = await response.json();
  return {
    ...invoice,
    payment_hash: invoice.payment_hash ?? invoice.invoice_id,
  };
}

export async function checkInvoice(payment_hash: string) {
  const response = await fetch(`${API_BASE_URL}/invoices/${payment_hash}`);
  if (!response.ok) {
    throw new Error("Failed to check invoice status");
  }
  const invoice = await response.json();
  return { ...invoice, paid: invoice.status === "paid" };
}

export async function getForm(form_id: string) {
  const response = await fetch(`${API_BASE_URL}/forms/${form_id}`, {
    headers: getAuthHeaders(),
  });
  if (!response.ok) {
    throw new Error("Form not found");
  }
  return response.json();
}

// Backwards-compatible alias for the legacy "site" terminology.
export const getSite = getForm;

export async function getMessages(formId?: string) {
  const response = await fetch(`${API_BASE_URL}/messages`, {
    headers: getAuthHeaders(),
  });
  if (!response.ok) {
    throw new Error("Failed to load messages");
  }
  const messages = await response.json();
  return formId ? messages.filter((m: { form_id: string }) => m.form_id === formId) : messages;
}

// Backwards-compatible alias for the legacy "submission" terminology.
export const getSubmissions = getMessages;

export async function getForms() {
  const response = await fetch(`${API_BASE_URL}/forms`, {
    headers: getAuthHeaders(),
  });
  if (!response.ok) {
    throw new Error("Failed to load forms");
  }
  return response.json();
}

export async function createForm(data: { name: string; domain: string; amount_sats: number }) {
  const response = await fetch(`${API_BASE_URL}/forms`, {
    method: "POST",
    headers: {
      "Content-Type": "application/json",
      ...getAuthHeaders(),
    },
    body: JSON.stringify({
      name: data.name,
      domain: data.domain,
      amount_sats: data.amount_sats,
    }),
  });

  if (!response.ok) {
    throw new Error("Failed to create form");
  }

  return response.json();
}

export async function updateForm(
  id: string,
  data: { name: string; domain: string; amount_sats: number },
) {
  const response = await fetch(`${API_BASE_URL}/forms/${id}`, {
    method: "PUT",
    headers: {
      "Content-Type": "application/json",
      ...getAuthHeaders(),
    },
    body: JSON.stringify({
      name: data.name,
      domain: data.domain,
      amount_sats: data.amount_sats,
    }),
  });

  if (!response.ok) {
    throw new Error("Failed to update form");
  }

  return response.json();
}

export async function deleteForm(id: string) {
  const response = await fetch(`${API_BASE_URL}/forms/${id}`, {
    method: "DELETE",
    headers: getAuthHeaders(),
  });

  if (!response.ok) {
    throw new Error("Failed to delete form");
  }
}

// Withdrawal is not implemented by the Go backend yet; this remains on the
// legacy backend surface until the withdrawal milestone lands.
export async function withdrawSats(site_id: string, invoice: string) {
  const response = await fetch(`${API_BASE_URL}/withdraw`, {
    method: "POST",
    headers: {
      "Content-Type": "application/json",
      ...getAuthHeaders(),
    },
    body: JSON.stringify({ site_id, invoice }),
  });

  if (!response.ok) {
    const errorText = await response.text();
    throw new Error(errorText || "Failed to process withdrawal");
  }

  return response.json();
}
