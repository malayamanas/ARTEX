# web/src/stores/company/company-store.ts

- CompanyState · type · L10-L14 — type CompanyState = { companyId: number | null; companyName: string; setCompany: (id: number | null, name?: string) => void; };
- useActiveCompany · function · L29-L32 — function useActiveCompany(): string | undefined
- useActiveCompanyID · function · L35-L37 — function useActiveCompanyID(): number | null
