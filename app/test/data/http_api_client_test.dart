import 'dart:convert';

import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:verclaim_app/data/api_client.dart';
import 'package:verclaim_app/data/http_api_client.dart';
import 'package:verclaim_app/domain/models.dart';

/// The client that talks to the Go service, against a stub of that service.
///
/// What is asserted here is the boundary: the paths it calls, the header every
/// request carries, and that a rejection arrives as the service's own field
/// errors rather than as one lump of text a form cannot place.
void main() {
  test('it sends the profile header and reads the catalogue back', () async {
    late http.Request seen;
    final client = HttpApiClient(
      client: MockClient((req) async {
        seen = req;
        return http.Response(
          jsonEncode(<String, dynamic>{
            'sites': <dynamic>[
              <String, dynamic>{
                'code': 'NODE-NVMRC',
                'ecosystem': 'node',
                'kind': 'dev-pin',
                'title': 'The .nvmrc file',
                'locator': 'the whole file',
                'leavesOpen': 'it says nothing about CI',
                'anchorRank': 10,
                'active': true,
                'source': 'seed',
                'recognised': true,
              },
            ],
          }),
          200,
          headers: <String, String>{'content-type': 'application/json'},
        );
      }),
    );

    final sites = await client.listSites(includeRetired: true);
    expect(sites.single.code, 'NODE-NVMRC');
    expect(sites.single.kind, Kind.devPin);
    expect(sites.single.source, Source.seed);
    expect(seen.url.path, '/api/sites');
    expect(seen.url.queryParameters['includeRetired'], 'true');
    expect(seen.headers['X-Profile-Id'], '1');
  });

  test('a rejection arrives as the field errors the service sent', () async {
    final client = HttpApiClient(
      client: MockClient((req) async => http.Response(
            jsonEncode(<String, dynamic>{
              'errors': <String, String>{'bundle': 'there is nothing to take a census of'},
            }),
            400,
            headers: <String, String>{'content-type': 'application/json'},
          )),
    );
    await expectLater(
      () => client.census(rootLabel: 'x', bundle: ''),
      throwsA(isA<ApiException>()
          .having((e) => e.statusCode, 'statusCode', 400)
          .having((e) => e.forField('bundle'), 'bundle',
              'there is nothing to take a census of')),
    );
  });

  test('a service that is not running is reported as unreachable, not as a status',
      () async {
    final client = HttpApiClient(
      client: MockClient((req) async => throw http.ClientException('connection refused')),
    );
    await expectLater(
      () => client.listSettings(),
      throwsA(isA<ApiException>().having((e) => e.isUnreachable, 'isUnreachable', isTrue)),
    );
  });

  test('a census comes back with its rows and their anchors', () async {
    final client = HttpApiClient(
      client: MockClient((req) async => http.Response(
            jsonEncode(<String, dynamic>{
              'census': <String, dynamic>{
                'rootLabel': 'example',
                'filesRead': 1,
                'rows': <dynamic>[
                  <String, dynamic>{
                    'rowNo': 1,
                    'siteCode': 'NODE-NVMRC',
                    'ecosystem': 'node',
                    'kind': 'dev-pin',
                    'group': 'node',
                    'rawValue': '22.9.0',
                    'normalised': '22.9.0 up to 22.9.1',
                    'severity': 4,
                    'relation': 'anchor',
                    'fileCount': 1,
                    'leavesOpen': 'it says nothing about CI',
                    'note': 'the anchor',
                    'occurrences': <dynamic>[
                      <String, dynamic>{'path': '.nvmrc', 'line': 1, 'locator': 'the whole file'},
                    ],
                  },
                ],
              },
            }),
            200,
            headers: <String, String>{'content-type': 'application/json'},
          )),
    );
    final census = await client.census(rootLabel: 'example', bundle: 'x');
    expect(census.rows.single.severity, Severity.agreed);
    expect(census.rows.single.relation, Relation.anchor);
    expect(census.rows.single.at.path, '.nvmrc');
  });
}
