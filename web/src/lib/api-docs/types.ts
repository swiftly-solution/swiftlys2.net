export type {
    ApiType,
    ApiMember,
    ApiParameter,
    ApiException,
    ApiTypeParameter,
    TypeRefToken,
} from "@/lib/sdk";

export type ApiTypeKind = string;

export type ApiCategory = { category: string; namespace: string };

export type ApiBranch = "stable" | "beta";
