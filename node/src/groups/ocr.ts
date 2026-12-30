import {requireAccessToken} from '../context.js';
import {QdmpValidationError} from '../errors.js';
import {getRouteMeta} from '../generated/route-meta.js';
import type {
  OcrRecognizeData,
  OcrRecognizeRequest,
  QdmpContext,
} from '../types.js';
import type {GroupDeps} from './base.js';

export class OcrGroup {
  constructor(private readonly deps: GroupDeps) {}

  async recognize(
    ctx: QdmpContext,
    params: OcrRecognizeRequest,
  ): Promise<OcrRecognizeData> {
    const accessToken = requireAccessToken(ctx);
    const route = getRouteMeta('ocrRecognize');
    const value = params.imageBase64?.trim() ?? '';
    const comma = value.indexOf(',');
    const imageBase64 =
      value.startsWith('data:') && comma >= 0
        ? value.slice(comma + 1).trim()
        : value;
    if (!imageBase64 || imageBase64.startsWith('data:')) {
      throw new QdmpValidationError('imageBase64 must contain image data');
    }
    return this.deps.http.request<OcrRecognizeData>({
      method: route.method,
      path: route.path,
      authScheme: route.authScheme,
      accessToken,
      qdmpVersion: this.deps.qdmpVersion,
      body: {imageBase64},
    });
  }
}
