import { http } from "@/lib/api";

export type AccountRole = "administrator" | "operator" | "viewer";
export type AccountSource = "local" | "saml" | "ldap";

export type ManagedAccount = {
  id: number;
  username: string;
  display_name: string;
  source: string;
  role: AccountRole;
  is_break_glass: boolean;
  disabled_at?: string;
};

type DirectorySettings = {
  URL: string;
  ProviderID: string;
  BaseDN: string;
  LoginAttribute: "uid" | "sAMAccountName";
  BindDN: string;
  BindPassword: string;
};

type ProviderInput = {
  Origin: string;
  SAML: boolean;
  Metadata: string;
  LDAP: DirectorySettings | null;
};

export type EnterpriseProviders = ProviderInput & {
  BindPasswordSet: boolean;
  SAMLProviderID: string;
};

type AccountInput = {
  username: string;
  display_name: string;
  role: AccountRole;
  source: AccountSource;
  password: string;
  subject: string;
  provider_id: string;
};

const root = "/settings/access";
export const currentAccountKey = ["current-account"] as const;

export const accessApi = {
  me: () => http<{ id: number; username: string; role: AccountRole }>("/me"),
  providers: () => http<EnterpriseProviders>(`${root}/providers`),
  setProviders: (value: ProviderInput) =>
    http<EnterpriseProviders>(`${root}/providers`, { method: "PUT", body: JSON.stringify(value) }),
  users: () => http<ManagedAccount[]>(`${root}/users`),
  createUser: (value: AccountInput) =>
    http<{ ok: boolean }>(`${root}/users`, { method: "POST", body: JSON.stringify(value) }),
  updateUser: (id: number, role: AccountRole, disabled: boolean) =>
    http<void>(`${root}/users/${id}`, { method: "PATCH", body: JSON.stringify({ role, disabled }) }),
  resetPassword: (id: number, password: string) =>
    http<void>(`${root}/users/${id}/password`, { method: "PUT", body: JSON.stringify({ password }) }),
};
