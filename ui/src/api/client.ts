import createFetchClient from "openapi-fetch";
import createClient from "openapi-react-query";

import type { paths } from "./schema.gen";

// The client of the contract in cli/api/ui.openapi.yaml. schema.gen.ts is
// generated from it: run `pnpm gen:api` after changing the contract.
export const fetchClient = createFetchClient<paths>({ baseUrl: "/api" });

export const api = createClient(fetchClient);
