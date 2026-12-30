import type {components} from './generated/schema.js';

/**
 * Hand-authored request/response shapes for the qdmp OpenAPI operations,
 * mirroring shared/openapi.yaml (int64/uint64 fields are string on the
 * wire — see that file's field-level notes for the real-world evidence).
 * These are intentionally plain, narrow interfaces. The generated schema
 * supplies shared API types, while this file keeps the public method
 * parameter and result names stable. The hand-written
 * groups/*.ts call sites are the actual
 * source of truth for what shape each method returns to callers.
 */

/** Call-site context every business (non-auth) operation requires. Callers
 * must always pass a token explicitly — the SDK never silently substitutes
 * an app-level token for a missing user-level one. */
export interface QdmpContext {
  accessToken: string;
}

// ---- auth ----

/** The complete 应用凭证 (grantType=CLIENT_CREDENTIALS) handed back to
 * callers. The server returns all four fields for this grant too — a real,
 * non-empty `refreshToken` and an always-empty `openId` (no end user is
 * involved) — so callers get the full credential, not just the token
 * string. */
export interface AppAccessTokenData {
  accessToken: string;
  expiresAt: string;
  /** Non-empty in practice, but deliberately not validated: the SDK renews
   * the 应用凭证 by re-running the CLIENT_CREDENTIALS grant, so this value is
   * only passed through for callers who want to renew it themselves. */
  refreshToken: string;
  /** Always an empty string for CLIENT_CREDENTIALS — kept so the shape
   * matches {@link UserAccessTokenData}. */
  openId: string;
}

/** The complete 用户授权凭证 (grantType=AUTHORIZATION_CODE). Bound to a real
 * end user, so `refreshToken`/`openId` are both required to be non-empty. */
export interface UserAccessTokenData {
  accessToken: string;
  refreshToken: string;
  expiresAt: string;
  openId: string;
}

export interface RefreshTokenData {
  accessToken: string;
  expiresAt: string;
}

// ---- user ----

export interface UserMeData {
  id?: string;
  nickname?: string;
  avatar?: string;
  identityTags?: Array<Record<string, unknown>>;
  interestTags?: Array<Record<string, unknown>>;
}

// ---- island ----

export interface IslandInfo {
  id?: string;
  name?: string;
  image?: string;
  joined?: boolean;
}

export interface IslandDetailParams {
  id: string;
}

export interface IslandDetailData {
  island?: IslandInfo;
}

export interface IslandSearchParams {
  keyword: string;
  limit?: number;
  offset?: number;
}
export interface IslandIsJoinedParams {
  islandId: string;
}
export interface IslandJoinedParams {
  limit?: number;
  offset?: number;
  orderBy?: 'JOIN_TIME' | 'LAST_POST_TIME';
}
export type IslandJoinedStatus = components['schemas']['IslandJoinedStatus'];
export type IslandPage = components['schemas']['IslandPage'];

// ---- spu ----

export interface SpuInfo {
  id?: string;
  name?: string;
  image?: string;
  whiteBgPng?: string;
  typeId?: string;
  typeName?: string;
  wishCount?: string;
  markCount?: string;
  wishCount3day?: string;
  markCount3day?: string;
  entryProfileItems?: Array<Record<string, unknown>>;
}

export interface SpuDetailParams {
  id: string;
}

export interface SpuDetailData {
  spu?: SpuInfo;
}

export interface SpuSearchItem {
  id?: string;
  name?: string;
  image?: string;
  typeId?: string;
  typeName?: string;
  wishCount?: string;
  markCount?: string;
  [key: string]: unknown;
}

export interface SpuSearchParams {
  keyword?: string;
  ipTag?: string;
  typeId?: string;
  megaId?: string;
  classification?: string;
  filterOptions?: string[];
  onlyMega?: boolean;
  onlySpu?: boolean;
  offset?: string;
  limit?: string;
}

export interface SpuSearchData {
  items?: SpuSearchItem[];
  totalCount?: string;
}

// ---- tag ----

export interface TagInfo {
  id?: string;
  name?: string;
  image?: string;
  typeId?: string;
  typeName?: string;
  island?: IslandInfo | null;
}

export interface TagDetailParams {
  id: string;
}

export interface TagDetailData {
  tag?: TagInfo;
}

export interface TagSearchParams {
  keyword?: string;
  typeId?: string;
  classification?: string;
  filterOptions?: string[];
  offset?: string;
  limit?: string;
}

export interface TagSearchData {
  items?: TagInfo[];
  totalCount?: string;
}

export type TagFollowParams = components['schemas']['TagFollowRequest'];
export interface TagFollowingParams {
  limit?: string;
  offset?: string;
}
export type TagFollowingPage = components['schemas']['TagFollowingPage'];

export type C2cGamePriceLineRequest =
  components['schemas']['C2cGamePriceLineRequest'];
export type C2cGamePriceLineData =
  components['schemas']['C2cGamePriceLineData'];
export type C2cGamePriceModuleRequest =
  components['schemas']['C2cGamePriceModuleRequest'];
export type C2cGamePriceModuleData =
  components['schemas']['C2cGamePriceModuleData'];
export type C2cPingData = components['schemas']['C2cPingData'];
export type OcrRecognizeRequest = components['schemas']['OcrRecognizeRequest'];
export type OcrRecognizeData = Record<string, unknown>;

// ---- marks ----

export interface MarkRating {
  value?: number;
}

/** int64 ID 在 JavaScript 中统一以字符串传递，避免精度丢失。 */
export interface PostDetailParams {
  postId: string;
}
export interface PostListParams {
  offset?: string;
  limit?: string;
}
export type PostData = Record<string, unknown>;
export interface CommentCreateParams {
  postId: string;
  content: string;
}
export interface CommentReplyParams {
  commentId: string;
  content: string;
}
export interface CommentLikeParams {
  commentId: string;
  liked: boolean;
}
export interface PostCommentsParams {
  postId: string;
  limit?: string;
  offset?: string;
}
export interface CommentRepliesParams {
  commentId: string;
  limit?: string;
  cursor?: string;
}
export interface CreateCommentData {
  id: string;
}
export interface CommentItem {
  id: string;
  content?: string;
  createdAt?: string;
  creator?: Record<string, unknown>;
  replyToUser?: Record<string, unknown>;
  rootCommentId?: string;
  replyCommentId?: string;
  likeCount?: number;
  liked?: boolean;
}
export interface CommentThread {
  comment?: CommentItem;
  replies?: CommentItem[];
  replyCount?: number;
}
export interface PostCommentsData {
  items?: CommentThread[];
  count?: number;
}
export interface CommentRepliesData {
  items?: CommentItem[];
  count?: number;
  hasMore?: boolean;
  cursor?: string;
}

export interface MarkSpuSummary {
  id?: string;
  name?: string;
  image?: string;
}

export interface MarkAddParams {
  spuId: string;
  rating?: MarkRating;
}
export interface MarkBatchAddParams {
  spuIds: string[];
}
export interface MarkBatchAddData {
  result?: Record<string, string>;
}

export interface MarkAddData {
  id?: string;
}

export interface MarkListItem {
  id?: string;
  spu?: MarkSpuSummary;
  markAt?: string;
  count?: string;
  rating?: MarkRating | null;
  createdAt?: string;
  typeId?: string;
}

export interface MarkListParams {
  limit: string;
  offset: string;
}

export interface MarkListData {
  items?: MarkListItem[];
  totalCount?: string;
}

export interface MarkSearchParams {
  typeId?: string;
  limit: string;
  offset: string;
}

export type MarkSearchData = MarkListData;

export interface MarkDetailParams {
  id: string;
  limit: string;
  offset: string;
}

export interface MarkHistoryItem {
  id?: string;
  markAt?: string;
  createdAt?: string;
}

export interface MarkDetailData {
  id?: string;
  spu?: MarkSpuSummary;
  markAt?: string;
  count?: string;
  rating?: MarkRating | null;
  createdAt?: string;
  typeId?: string;
  typeName?: string;
  marks?: MarkHistoryItem[];
  hasMore?: boolean;
}

// ---- wishspu ----

export type WishSpuType = 'WISH_SPU_TYPE_SPU';

export interface WishAddParams {
  ids: string[];
  type: WishSpuType;
}

export interface WishAddData {
  successCount?: string;
}

export interface WishCancelParams {
  ids: string[];
  type: WishSpuType;
}

export interface WishCancelData {
  successCount?: string;
}

export interface WishListItem {
  id?: string;
  spu?: MarkSpuSummary;
  typeId?: string;
  markAt?: string;
  createdAt?: string;
}

export interface WishListParams {
  typeId?: string;
  offset: string;
  limit: string;
}

export interface WishListData {
  items?: WishListItem[];
  totalCount?: string;
}

// ---- genai ----

export interface GenaiContentPart {
  text?: string;
  fileData?: {fileUri?: string; mimeType?: string};
  [key: string]: unknown;
}

export interface GenaiContent {
  role: string;
  parts: GenaiContentPart[];
}

export interface GenaiGenerateParams {
  model: string;
  contents: GenaiContent[];
  generationConfig?: Record<string, unknown>;
  safetySettings?: Array<Record<string, unknown>>;
  tools?: Array<Record<string, unknown>>;
}

export interface GenaiGenerateData {
  id?: string;
  status?: string;
}

export interface GenaiDetailParams {
  id: string;
}

export interface GenaiDetailData {
  id?: string;
  status?: 'PENDING' | 'RUNNING' | 'COMPLETED' | 'FAILED';
  response?: unknown;
}
