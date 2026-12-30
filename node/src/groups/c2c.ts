import {requireAccessToken} from '../context.js';
import {getRouteMeta} from '../generated/route-meta.js';
import type {
  C2cGamePriceLineData,
  C2cGamePriceLineRequest,
  C2cGamePriceModuleData,
  C2cGamePriceModuleRequest,
  C2cPingData,
  QdmpContext,
} from '../types.js';
import {type GroupDeps, validatePositiveId} from './base.js';

function validatePriceRequest(params: C2cGamePriceModuleRequest): void {
  validatePositiveId('id', params.id);
  for (const id of params.specIDs ?? []) {
    validatePositiveId('specIDs', id);
  }
}

export class C2cGroup {
  constructor(private readonly deps: GroupDeps) {}

  /** 使用应用令牌，查询前请核实 SPU 的类目和 IP 在官网允许范围内。 */
  async gamePriceLine(
    ctx: QdmpContext,
    params: C2cGamePriceLineRequest,
  ): Promise<C2cGamePriceLineData> {
    const accessToken = requireAccessToken(ctx);
    const route = getRouteMeta('c2cGamePriceLine');
    validatePriceRequest(params);
    return this.deps.http.request<C2cGamePriceLineData>({
      method: route.method,
      path: route.path,
      authScheme: route.authScheme,
      accessToken,
      qdmpVersion: this.deps.qdmpVersion,
      body: {
        id: params.id,
        bucketLength: params.bucketLength,
        specIDs: params.specIDs,
      },
    });
  }

  /** 使用应用令牌，查询前请核实 SPU 的类目和 IP 在官网允许范围内。 */
  async gamePriceModule(
    ctx: QdmpContext,
    params: C2cGamePriceModuleRequest,
  ): Promise<C2cGamePriceModuleData> {
    const accessToken = requireAccessToken(ctx);
    const route = getRouteMeta('c2cGamePriceModule');
    validatePriceRequest(params);
    return this.deps.http.request<C2cGamePriceModuleData>({
      method: route.method,
      path: route.path,
      authScheme: route.authScheme,
      accessToken,
      qdmpVersion: this.deps.qdmpVersion,
      body: {id: params.id, specIDs: params.specIDs},
    });
  }

  async ping(ctx: QdmpContext): Promise<C2cPingData> {
    const accessToken = requireAccessToken(ctx);
    const route = getRouteMeta('c2cPing');
    return this.deps.http.request<C2cPingData>({
      method: route.method,
      path: route.path,
      authScheme: route.authScheme,
      accessToken,
      qdmpVersion: this.deps.qdmpVersion,
    });
  }
}
