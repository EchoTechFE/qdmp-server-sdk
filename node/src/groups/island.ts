import {requireAccessToken} from '../context.js';
import {QdmpValidationError} from '../errors.js';
import {getRouteMeta} from '../generated/route-meta.js';
import type {
  IslandDetailData,
  IslandDetailParams,
  IslandIsJoinedParams,
  IslandJoinedParams,
  IslandJoinedStatus,
  IslandPage,
  IslandSearchParams,
  QdmpContext,
} from '../types.js';
import type {GroupDeps} from './base.js';

export class IslandGroup {
  constructor(private readonly deps: GroupDeps) {}

  async detail(
    ctx: QdmpContext,
    params: IslandDetailParams,
  ): Promise<IslandDetailData> {
    const accessToken = requireAccessToken(ctx);
    const route = getRouteMeta('islandDetail');
    return this.deps.http.request<IslandDetailData>({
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
    params: IslandSearchParams,
  ): Promise<IslandPage> {
    const accessToken = requireAccessToken(ctx);
    const route = getRouteMeta('islandSearch');
    if (!params.keyword || [...params.keyword].length > 32) {
      throw new QdmpValidationError('keyword must contain 1 to 32 characters');
    }
    validatePaging(params);
    return this.deps.http.request<IslandPage>({
      method: route.method,
      path: route.path,
      authScheme: route.authScheme,
      accessToken,
      qdmpVersion: this.deps.qdmpVersion,
      query: {
        keyword: params.keyword,
        limit: params.limit,
        offset: params.offset,
      },
    });
  }

  async isJoined(
    ctx: QdmpContext,
    params: IslandIsJoinedParams,
  ): Promise<IslandJoinedStatus> {
    const accessToken = requireAccessToken(ctx);
    const route = getRouteMeta('islandIsJoined');
    if (!params.islandId?.trim()) {
      throw new QdmpValidationError('islandId is required');
    }
    return this.deps.http.request<IslandJoinedStatus>({
      method: route.method,
      path: route.path,
      authScheme: route.authScheme,
      accessToken,
      qdmpVersion: this.deps.qdmpVersion,
      query: {islandId: params.islandId},
    });
  }

  async joined(
    ctx: QdmpContext,
    params: IslandJoinedParams = {},
  ): Promise<IslandPage> {
    const accessToken = requireAccessToken(ctx);
    const route = getRouteMeta('islandJoined');
    validatePaging(params);
    if (
      params.orderBy !== undefined &&
      params.orderBy !== 'JOIN_TIME' &&
      params.orderBy !== 'LAST_POST_TIME'
    ) {
      throw new QdmpValidationError('Invalid island orderBy');
    }
    return this.deps.http.request<IslandPage>({
      method: route.method,
      path: route.path,
      authScheme: route.authScheme,
      accessToken,
      qdmpVersion: this.deps.qdmpVersion,
      query: {
        limit: params.limit,
        offset: params.offset,
        orderBy: params.orderBy,
      },
    });
  }
}

function validatePaging({limit = 20, offset = 0}: IslandJoinedParams): void {
  if (!Number.isInteger(limit) || limit < 1 || limit > 50) {
    throw new QdmpValidationError('limit must be an integer from 1 to 50');
  }
  if (!Number.isInteger(offset) || offset < 0) {
    throw new QdmpValidationError('offset must be a non-negative integer');
  }
}
