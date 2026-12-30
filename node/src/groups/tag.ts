import {requireAccessToken} from '../context.js';
import {QdmpValidationError} from '../errors.js';
import {getRouteMeta} from '../generated/route-meta.js';
import type {
  QdmpContext,
  TagDetailData,
  TagDetailParams,
  TagSearchData,
  TagSearchParams,
  TagFollowParams,
  TagFollowingPage,
  TagFollowingParams,
} from '../types.js';
import type {GroupDeps} from './base.js';

export class TagGroup {
  constructor(private readonly deps: GroupDeps) {}

  async detail(
    ctx: QdmpContext,
    params: TagDetailParams,
  ): Promise<TagDetailData> {
    const accessToken = requireAccessToken(ctx);
    const route = getRouteMeta('tagDetail');
    return this.deps.http.request<TagDetailData>({
      method: route.method,
      path: route.path,
      authScheme: route.authScheme,
      accessToken,
      qdmpVersion: this.deps.qdmpVersion,
      query: {id: params.id},
    });
  }

  async search(
    ctx: QdmpContext,
    params: TagSearchParams,
  ): Promise<TagSearchData> {
    const accessToken = requireAccessToken(ctx);
    const route = getRouteMeta('tagSearch');
    return this.deps.http.request<TagSearchData>({
      method: route.method,
      path: route.path,
      authScheme: route.authScheme,
      accessToken,
      qdmpVersion: this.deps.qdmpVersion,
      query: {
        keyword: params.keyword,
        typeId: params.typeId,
        classification: params.classification,
        filterOptions: params.filterOptions,
        offset: params.offset,
        limit: params.limit,
      },
    });
  }

  async follow(ctx: QdmpContext, params: TagFollowParams): Promise<void> {
    const accessToken = requireAccessToken(ctx);
    const route = getRouteMeta('tagFollow');
    if (!params.tagId?.trim()) {
      throw new QdmpValidationError('tagId is required');
    }
    await this.deps.http.request<unknown>({
      method: route.method,
      path: route.path,
      authScheme: route.authScheme,
      accessToken,
      qdmpVersion: this.deps.qdmpVersion,
      body: {tagId: params.tagId},
    });
  }

  async following(
    ctx: QdmpContext,
    params: TagFollowingParams = {},
  ): Promise<TagFollowingPage> {
    const accessToken = requireAccessToken(ctx);
    const route = getRouteMeta('tagFollowing');
    const {limit = '20', offset = '0'} = params;
    if (
      !/^\d+$/.test(limit) ||
      !/^\d+$/.test(offset) ||
      Number(limit) < 1 ||
      Number(limit) + Number(offset) > 1000
    ) {
      throw new QdmpValidationError(
        'limit must be positive, offset non-negative, and their sum at most 1000',
      );
    }
    return this.deps.http.request<TagFollowingPage>({
      method: route.method,
      path: route.path,
      authScheme: route.authScheme,
      accessToken,
      qdmpVersion: this.deps.qdmpVersion,
      query: {limit: params.limit, offset: params.offset},
    });
  }
}
