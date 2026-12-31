"use client";

import { cloneElement, type FormEvent, type ReactElement, useId, useState } from "react";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { toast } from "sonner";

import { ReadErrorNotice } from "@/components/read-error-notice";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import { Textarea } from "@/components/ui/textarea";
import { t } from "@/i18n";
import {
  type AccountRole,
  type AccountSource,
  accessApi,
  type EnterpriseProviders,
  type ManagedAccount,
} from "@/lib/access-api";

const providersKey = ["access-providers"] as const;
const usersKey = ["managed-accounts"] as const;

const blankDirectory = {
  URL: "",
  ProviderID: "",
  BaseDN: "",
  LoginAttribute: "sAMAccountName",
  BindDN: "",
  BindPassword: "",
} as const;

function Field({ label, children }: { label: string; children: ReactElement<{ id?: string }> }) {
  const id = useId();
  return (
    <div className="grid min-w-0 gap-1.5 font-medium text-sm">
      <label htmlFor={id}>{label}</label>
      {cloneElement(children, { id })}
    </div>
  );
}

const roleLabels = {
  administrator: t("Administrator"),
  operator: t("Operator"),
  viewer: t("Viewer"),
};

const selectStyle = "bg-background border-input min-h-9 w-full rounded-md border px-3 text-sm";

function RoleSelect({ id, role, onChange }: { id?: string; role: AccountRole; onChange: (role: AccountRole) => void }) {
  return (
    <select
      id={id}
      className={selectStyle}
      value={role}
      onChange={(event) => onChange(event.target.value as AccountRole)}
    >
      <option value="administrator">{roleLabels.administrator}</option>
      <option value="operator">{roleLabels.operator}</option>
      <option value="viewer">{roleLabels.viewer}</option>
    </select>
  );
}

export function AccessSettings({ currentID }: { currentID: number }) {
  const providers = useQuery({ queryKey: providersKey, queryFn: accessApi.providers });
  const users = useQuery({ queryKey: usersKey, queryFn: accessApi.users });

  return (
    <section className="grid gap-4 md:gap-6" aria-label={t("Access management")}>
      {providers.isError && <ReadErrorNotice error={providers.error} onRetry={() => void providers.refetch()} />}
      {providers.data && <ProvidersForm saved={providers.data} />}

      <Card>
        <CardHeader>
          <CardTitle>{t("User accounts")}</CardTitle>
          <CardDescription>
            {t(
              "Administrators manage the instance. Operators run engagements. Viewers can read tasks, assets and findings.",
            )}
          </CardDescription>
        </CardHeader>
        <CardContent className="space-y-4">
          {users.isError && <ReadErrorNotice error={users.error} onRetry={() => void users.refetch()} />}
          {(users.isPending || providers.isPending) && <p role="status">{t("Loading…")}</p>}
          {users.data?.map((user) => (
            <AccountRow key={`${user.id}:${user.role}:${user.disabled_at ?? ""}`} user={user} currentID={currentID} />
          ))}
          {users.data && (
            <CreateAccount
              key={JSON.stringify([
                providers.data?.SAMLProviderID,
                providers.data?.LDAP?.ProviderID,
                providers.data?.LDAP?.LoginAttribute,
              ])}
              providers={providers.data}
            />
          )}
        </CardContent>
      </Card>
    </section>
  );
}

function ProvidersForm({ saved }: { saved: EnterpriseProviders }) {
  const client = useQueryClient();
  const [origin, setOrigin] = useState(saved.Origin);
  const [saml, setSaml] = useState(saved.SAML);
  const [metadata, setMetadata] = useState(saved.Metadata);
  const [ldap, setLdap] = useState(Boolean(saved.LDAP));
  const [directory, setDirectory] = useState<NonNullable<EnterpriseProviders["LDAP"]>>(saved.LDAP ?? blankDirectory);

  const save = useMutation({
    mutationFn: () =>
      accessApi.setProviders({ Origin: origin, SAML: saml, Metadata: metadata, LDAP: ldap ? directory : null }),
    onSuccess: (result) => {
      client.setQueryData(providersKey, result);
      setOrigin(result.Origin);
      setMetadata(result.Metadata);
      setDirectory(result.LDAP ?? blankDirectory);
      toast.success(t("Sign-in settings saved"));
    },
    onError: (error) => toast.error(error.message),
  });
  const passwordStored =
    saved.BindPasswordSet &&
    saved.LDAP?.URL === directory.URL &&
    saved.LDAP.BindDN === directory.BindDN &&
    saved.LDAP.ProviderID === directory.ProviderID;

  return (
    <Card>
      <CardHeader>
        <CardTitle>{t("Enterprise sign-in")}</CardTitle>
        <CardDescription>
          {t("Configure SAML and LDAPS. Local sign-in remains available for recovery.")}
        </CardDescription>
      </CardHeader>
      <CardContent>
        <form
          onSubmit={(event) => {
            event.preventDefault();
            save.mutate();
          }}
        >
          <fieldset disabled={save.isPending} className="grid gap-4">
            <Field label={t("Public HTTPS origin")}>
              <Input
                type="url"
                value={origin}
                onChange={(event) => setOrigin(event.target.value)}
                placeholder="https://console.example.org"
                required={saml || ldap}
              />
            </Field>

            <label className="flex items-center gap-2 font-medium">
              <input type="checkbox" checked={saml} onChange={(event) => setSaml(event.target.checked)} />
              {t("Enable SAML")}
            </label>
            {saml && (
              <div className="space-y-3 rounded-md border p-3">
                <Field label={t("IdP metadata XML")}>
                  <Textarea
                    rows={5}
                    value={metadata}
                    spellCheck={false}
                    required
                    className="font-mono"
                    onChange={(event) => setMetadata(event.target.value)}
                  />
                </Field>
                {origin.trim() && (
                  <dl className="grid gap-1 break-all text-sm">
                    <dt>{t("SP entity ID and metadata URL")}</dt>
                    <dd className="font-mono text-muted-foreground">
                      {origin.trim().replace(/\/$/, "")}/api/auth/saml/metadata
                    </dd>
                    <dt>{t("ACS URL")}</dt>
                    <dd className="font-mono text-muted-foreground">
                      {origin.trim().replace(/\/$/, "")}/api/auth/saml/acs
                    </dd>
                  </dl>
                )}
              </div>
            )}

            <label className="flex items-center gap-2 font-medium">
              <input type="checkbox" checked={ldap} onChange={(event) => setLdap(event.target.checked)} />
              {t("Enable LDAPS")}
            </label>
            {ldap && (
              <div className="grid gap-3 rounded-md border p-3 md:grid-cols-2">
                <Field label={t("LDAPS URL")}>
                  <Input
                    type="url"
                    value={directory.URL}
                    required
                    placeholder="ldaps://directory.example.org:636"
                    onChange={(event) => setDirectory({ ...directory, URL: event.target.value })}
                  />
                </Field>
                <Field label={t("Directory provider ID")}>
                  <Input
                    value={directory.ProviderID}
                    required
                    onChange={(event) => setDirectory({ ...directory, ProviderID: event.target.value })}
                  />
                </Field>
                <Field label={t("Base DN")}>
                  <Input
                    value={directory.BaseDN}
                    required
                    onChange={(event) => setDirectory({ ...directory, BaseDN: event.target.value })}
                  />
                </Field>
                <Field label={t("Login attribute")}>
                  <select
                    className={selectStyle}
                    value={directory.LoginAttribute}
                    onChange={(event) =>
                      setDirectory({
                        ...directory,
                        LoginAttribute: event.target.value as typeof directory.LoginAttribute,
                      })
                    }
                  >
                    <option value="sAMAccountName">sAMAccountName</option>
                    <option value="uid">uid</option>
                  </select>
                </Field>
                <Field label={t("Bind DN")}>
                  <Input
                    value={directory.BindDN}
                    onChange={(event) => setDirectory({ ...directory, BindDN: event.target.value })}
                  />
                </Field>
                <Field label={t("Bind password")}>
                  <Input
                    type="password"
                    autoComplete="new-password"
                    value={directory.BindPassword}
                    placeholder={passwordStored ? t("Saved password") : undefined}
                    required={Boolean(directory.BindDN) && !passwordStored}
                    onChange={(event) => setDirectory({ ...directory, BindPassword: event.target.value })}
                  />
                </Field>
              </div>
            )}

            <Button type="submit" className="justify-self-start">
              {t("Save sign-in settings")}
            </Button>
          </fieldset>
        </form>
      </CardContent>
    </Card>
  );
}

function CreateAccount({ providers }: { providers?: EnterpriseProviders }) {
  const client = useQueryClient();
  const [source, setSource] = useState<AccountSource>("local");
  const [role, setRole] = useState<AccountRole>("operator");
  const [username, setUsername] = useState("");
  const [displayName, setDisplayName] = useState("");
  const [password, setPassword] = useState("");
  const [subject, setSubject] = useState("");
  const ldapID = providers?.LDAP ? `ldap:${providers.LDAP.ProviderID}` : "";
  const samlID = providers?.SAMLProviderID ?? "";
  const providerIDs = { local: "", saml: samlID, ldap: ldapID };
  const directorySubject = providers?.LDAP?.LoginAttribute === "uid" ? "entryUUID" : t("objectGUID (lowercase hex)");

  const create = useMutation({
    mutationFn: () =>
      accessApi.createUser({
        username,
        display_name: displayName,
        role,
        source,
        password: source === "local" ? password : "",
        subject: source === "local" ? "" : subject,
        provider_id: providerIDs[source],
      }),
    onSuccess: () => {
      setUsername("");
      setDisplayName("");
      setPassword("");
      setSubject("");
      toast.success(t("Account created"));
      return client.invalidateQueries({ queryKey: usersKey });
    },
    onError: (error) => toast.error(error.message),
  });

  return (
    <form
      onSubmit={(event) => {
        event.preventDefault();
        create.mutate();
      }}
      className="border-t pt-4"
    >
      <fieldset disabled={create.isPending} className="grid gap-3 md:grid-cols-2">
        <legend className="mb-3 font-medium">{t("Add account")}</legend>
        <Field label={t("Username")}>
          <Input
            autoComplete="off"
            value={username}
            maxLength={128}
            required
            onChange={(event) => setUsername(event.target.value)}
          />
        </Field>
        <Field label={t("Display name")}>
          <Input value={displayName} maxLength={128} onChange={(event) => setDisplayName(event.target.value)} />
        </Field>
        <Field label={t("Sign-in method")}>
          <select
            className={selectStyle}
            value={source}
            onChange={(event) => {
              const next = event.target.value as AccountSource;
              setSource(next);
              setSubject("");
              setPassword("");
            }}
          >
            <option value="local">{t("Local password")}</option>
            <option value="saml" disabled={!samlID}>
              SAML
            </option>
            <option value="ldap" disabled={!ldapID}>
              LDAPS
            </option>
          </select>
        </Field>
        <Field label={t("Role")}>
          <RoleSelect role={role} onChange={setRole} />
        </Field>
        {source === "local" ? (
          <Field label={t("Initial password")}>
            <Input
              type="password"
              value={password}
              required
              autoComplete="new-password"
              onChange={(event) => setPassword(event.target.value)}
            />
          </Field>
        ) : (
          <Field label={source === "saml" ? t("Persistent NameID") : directorySubject}>
            <Input value={subject} required maxLength={1024} onChange={(event) => setSubject(event.target.value)} />
          </Field>
        )}
        <div className="md:col-span-2">
          <Button type="submit">{t("Create account")}</Button>
        </div>
      </fieldset>
    </form>
  );
}

function AccountRow({ user, currentID }: { user: ManagedAccount; currentID: number }) {
  const client = useQueryClient();
  const [role, setRole] = useState(user.role);
  const [disabled, setDisabled] = useState(Boolean(user.disabled_at));
  const [password, setPassword] = useState("");
  const editable = !user.is_break_glass && user.id !== currentID;
  const update = useMutation({
    mutationFn: () => accessApi.updateUser(user.id, role, disabled),
    onSuccess: () => {
      toast.success(t("Account access saved"));
      return client.invalidateQueries({ queryKey: usersKey });
    },
    onError: (error) => toast.error(error.message),
  });
  const reset = useMutation({
    mutationFn: () => accessApi.resetPassword(user.id, password),
    onSuccess: () => {
      setPassword("");
      toast.success(t("Password reset"));
    },
    onError: (error) => toast.error(error.message),
  });
  const status = user.disabled_at ? t("Disabled") : t("Enabled");

  function saveAccess(event: FormEvent) {
    event.preventDefault();
    update.mutate();
  }

  return (
    <div className="rounded-md border p-3">
      <div className="flex flex-wrap items-baseline gap-x-3 gap-y-1">
        <p className="break-all font-medium">{user.display_name || user.username}</p>
        {user.display_name && <p className="break-all text-muted-foreground text-sm">{user.username}</p>}
        <p className="text-muted-foreground text-sm">
          {user.source.toUpperCase()} · {roleLabels[user.role]} · {user.is_break_glass ? t("Recovery account") : status}
        </p>
      </div>
      {editable && (
        <div className="mt-3 grid gap-3">
          <form onSubmit={saveAccess}>
            <fieldset disabled={update.isPending || reset.isPending} className="flex flex-wrap items-end gap-2">
              <Field label={t("Role")}>
                <RoleSelect role={role} onChange={setRole} />
              </Field>
              <Field label={t("Account status")}>
                <select
                  className={selectStyle}
                  value={String(disabled)}
                  onChange={(event) => setDisabled(event.target.value === "true")}
                >
                  <option value="false">{t("Enabled")}</option>
                  <option value="true">{t("Disabled")}</option>
                </select>
              </Field>
              <Button
                type="submit"
                variant="outline"
                disabled={role === user.role && disabled === Boolean(user.disabled_at)}
              >
                {t("Save access")}
              </Button>
            </fieldset>
          </form>
          {user.source === "local" && (
            <details>
              <summary className="cursor-pointer text-sm">{t("Reset password")}</summary>
              <form
                className="mt-2"
                onSubmit={(event) => {
                  event.preventDefault();
                  reset.mutate();
                }}
              >
                <fieldset disabled={reset.isPending || update.isPending} className="flex flex-wrap items-end gap-2">
                  <Field label={t("New password")}>
                    <Input
                      type="password"
                      autoComplete="new-password"
                      required
                      value={password}
                      onChange={(event) => setPassword(event.target.value)}
                    />
                  </Field>
                  <Button type="submit" variant="outline">
                    {t("Reset password")}
                  </Button>
                </fieldset>
              </form>
            </details>
          )}
        </div>
      )}
    </div>
  );
}
