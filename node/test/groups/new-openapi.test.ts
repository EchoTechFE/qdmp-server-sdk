import assert from 'node:assert/strict';
import {test} from 'node:test';
import type {MockAgent} from 'undici';

import {QdmpClient} from '../../src/client.js';
import {QdmpApiError, QdmpValidationError} from '../../src/errors.js';
import {createMockAgent, businessSuccess} from '../helpers/mock-http.js';

function makeClient(mockAgent: MockAgent) {
  return new QdmpClient({
    appId: 'app-id',
    appSecret: 'secret',
    dispatcher: mockAgent,
  });
}

void test('island search and membership methods use the documented paths and query fields', async () => {
  const {mockAgent, pool} = createMockAgent();
  pool
    .intercept({
      path: '/island/v1/search',
      method: 'GET',
      query: {keyword: 'cats', limit: '10', offset: '2'},
    })
    .reply(
      200,
      businessSuccess({items: [{id: '11', joined: false}], totalCount: '1'}),
    );
  pool
    .intercept({
      path: '/island/v1/isJoined',
      method: 'GET',
      query: {islandId: '11'},
    })
    .reply(200, businessSuccess({joined: true}));
  pool
    .intercept({
      path: '/island/v1/joined',
      method: 'GET',
      query: {limit: '20', offset: '0', orderBy: 'LAST_POST_TIME'},
    })
    .reply(
      200,
      businessSuccess({items: [{id: '11', joined: true}], totalCount: '1'}),
    );

  const client = makeClient(mockAgent);
  assert.equal(
    (
      await client.island.search(
        {accessToken: 'user'},
        {keyword: 'cats', limit: 10, offset: 2},
      )
    ).items?.[0]?.id,
    '11',
  );
  assert.equal(
    (await client.island.isJoined({accessToken: 'user'}, {islandId: '11'}))
      .joined,
    true,
  );
  assert.equal(
    (
      await client.island.joined(
        {accessToken: 'user'},
        {limit: 20, offset: 0, orderBy: 'LAST_POST_TIME'},
      )
    ).items?.length,
    1,
  );
});

void test('tag follow posts JSON and accepts a successful envelope without data', async () => {
  const {mockAgent, pool} = createMockAgent();
  pool
    .intercept({
      path: '/tag/v1/follow',
      method: 'POST',
      body: JSON.stringify({tagId: '22'}),
    })
    .reply(200, {code: 0, message: '', requestId: 'r1'});
  pool
    .intercept({
      path: '/tag/v1/following',
      method: 'GET',
      query: {limit: '20', offset: '0'},
    })
    .reply(200, businessSuccess({items: [{id: '22'}], totalCount: '1'}));

  const client = makeClient(mockAgent);
  await client.tag.follow({accessToken: 'user'}, {tagId: '22'});
  assert.equal(
    (
      await client.tag.following(
        {accessToken: 'user'},
        {limit: '20', offset: '0'},
      )
    ).items?.[0]?.id,
    '22',
  );
});

void test('C2C pricing methods send documented JSON and ping uses GET', async () => {
  const {mockAgent, pool} = createMockAgent();
  pool
    .intercept({
      path: '/c2c-openapi/v1/gamePriceLine',
      method: 'POST',
      body: JSON.stringify({id: '123', bucketLength: 'DAY', specIDs: ['4']}),
    })
    .reply(200, businessSuccess({prices: [], availableBucketLengths: ['DAY']}));
  pool
    .intercept({
      path: '/c2c-openapi/v1/gamePriceModule',
      method: 'POST',
      body: JSON.stringify({id: '123', specIDs: ['4']}),
    })
    .reply(200, businessSuccess({priceSummaryList: []}));
  pool
    .intercept({path: '/c2c-openapi/v1/ping', method: 'GET'})
    .reply(200, businessSuccess({message: 'ok'}));

  const client = makeClient(mockAgent);
  assert.deepEqual(
    (
      await client.c2c.gamePriceLine(
        {accessToken: 'app'},
        {id: '123', bucketLength: 'DAY', specIDs: ['4']},
      )
    ).prices,
    [],
  );
  assert.deepEqual(
    (
      await client.c2c.gamePriceModule(
        {accessToken: 'app'},
        {id: '123', specIDs: ['4']},
      )
    ).priceSummaryList,
    [],
  );
  assert.equal((await client.c2c.ping({accessToken: 'app'})).message, 'ok');
});

void test('C2C rejects failed HTTP and business responses before decoding data', async () => {
  const {mockAgent, pool} = createMockAgent();
  const client = makeClient(mockAgent);
  const ctx = {accessToken: 'app'};
  for (const [httpStatus, code] of [
    [403, 0],
    [200, '10009'],
  ] as const) {
    pool
      .intercept({path: '/c2c-openapi/v1/gamePriceLine', method: 'POST'})
      .reply(httpStatus, {code, message: 'denied', data: null});
    await assert.rejects(
      client.c2c.gamePriceLine(ctx, {id: '123'}),
      (error: unknown) =>
        error instanceof QdmpApiError &&
        error.httpStatus === httpStatus &&
        error.code === code,
    );
  }
});

void test('OCR sends the supplied plain Base64 string in JSON', async () => {
  const {mockAgent, pool} = createMockAgent();
  pool
    .intercept({
      path: '/ocr/v1/recognize',
      method: 'POST',
      body: JSON.stringify({imageBase64: 'YWJj'}),
    })
    .reply(200, businessSuccess({text: 'abc'}));

  const client = makeClient(mockAgent);
  assert.equal(
    (await client.ocr.recognize({accessToken: 'app'}, {imageBase64: 'YWJj'}))
      .text,
    'abc',
  );
});

void test('OCR strips the data URL prefix before sending the image', async () => {
  const {mockAgent, pool} = createMockAgent();
  pool
    .intercept({
      path: '/ocr/v1/recognize',
      method: 'POST',
      body: JSON.stringify({imageBase64: 'YWJj'}),
    })
    .reply(200, businessSuccess({text: 'abc'}));
  const client = makeClient(mockAgent);
  const result = await client.ocr.recognize(
    {accessToken: 'app'},
    {imageBase64: 'data:image/png;base64,YWJj'},
  );
  assert.equal(result.text, 'abc');
});

void test('new endpoints reject invalid parameters before sending requests', async () => {
  const {mockAgent} = createMockAgent();
  const client = makeClient(mockAgent);
  const ctx = {accessToken: 'token'};
  for (const request of [
    () => client.island.search(ctx, {keyword: '岛'.repeat(33)}),
    () => client.island.search(ctx, {keyword: ''}),
    () => client.island.joined(ctx, {limit: 51}),
    () => client.island.joined(ctx, {offset: -1}),
    () => client.island.isJoined(ctx, {islandId: ''}),
    () => client.tag.following(ctx, {offset: '981'}),
    () => client.tag.following(ctx, {limit: '0'}),
    () => client.tag.follow(ctx, {tagId: ' '}),
    () => client.tag.follow(ctx, {tagId: ''}),
    () => client.c2c.gamePriceLine(ctx, {id: '0'}),
    () => client.c2c.gamePriceModule(ctx, {id: '123', specIDs: ['-1']}),
    () => client.ocr.recognize(ctx, {imageBase64: ''}),
  ]) {
    await assert.rejects(request, QdmpValidationError);
  }
});
