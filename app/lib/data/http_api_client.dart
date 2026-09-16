import 'dart:convert';

import 'package:http/http.dart' as http;

import '../domain/models.dart';
import 'api_client.dart';

/// Talks to the Go service.
///
/// The service serves this interface itself, so the default base URL is empty
/// and every request is relative: the page is already on the right origin, and
/// hard-coding a port would break the moment the server is started on another
/// one.
class HttpApiClient implements ApiClient {
  HttpApiClient({
    String baseUrl = '',
    http.Client? client,
    this.profileId = 1,
  })  : _baseUrl = _stripTrailingSlash(baseUrl),
        _client = client ?? http.Client();

  final String _baseUrl;
  final http.Client _client;

  /// The profile every request is scoped to. One machine runs one, but it is
  /// always sent, because every query on the other side filters on it.
  final int profileId;

  static String _stripTrailingSlash(String s) =>
      s.endsWith('/') ? s.substring(0, s.length - 1) : s;

  Map<String, String> get _headers => <String, String>{
        'Content-Type': 'application/json; charset=utf-8',
        'Accept': 'application/json',
        'X-Profile-Id': '$profileId',
      };

  Uri _uri(String path, [Map<String, String>? query]) => Uri.parse(
        '$_baseUrl$path',
      ).replace(queryParameters: query == null || query.isEmpty ? null : query);

  @override
  Future<List<Site>> listSites({bool includeRetired = false}) async {
    final body = await _send(
      () => _client.get(
        _uri('/api/sites', includeRetired ? {'includeRetired': 'true'} : null),
        headers: _headers,
      ),
    );
    final sites = body['sites'] as List<dynamic>? ?? <dynamic>[];
    return sites
        .map((s) => Site.fromJson(s as Map<String, dynamic>))
        .toList(growable: false);
  }

  @override
  Future<Site> updateSite(String code, SiteUpdate update) async {
    final body = await _send(
      () => _client.put(
        _uri('/api/sites/${Uri.encodeComponent(code)}'),
        headers: _headers,
        body: jsonEncode(update.toJson()),
      ),
    );
    return Site.fromJson(body['site'] as Map<String, dynamic>? ?? body);
  }

  @override
  Future<Site> setSiteActive(String code, {required bool active}) async {
    final body = await _send(
      () => _client.put(
        _uri('/api/sites/${Uri.encodeComponent(code)}/active'),
        headers: _headers,
        body: jsonEncode(<String, dynamic>{'active': active}),
      ),
    );
    return Site.fromJson(body['site'] as Map<String, dynamic>? ?? body);
  }

  @override
  Future<List<Setting>> listSettings() async {
    final body = await _send(
      () => _client.get(_uri('/api/settings'), headers: _headers),
    );
    final settings = body['settings'] as List<dynamic>? ?? <dynamic>[];
    return settings
        .map((s) => Setting.fromJson(s as Map<String, dynamic>))
        .toList(growable: false);
  }

  @override
  Future<Setting> updateSetting(String key, int valueInt) async {
    final body = await _send(
      () => _client.put(
        _uri('/api/settings/${Uri.encodeComponent(key)}'),
        headers: _headers,
        body: jsonEncode(<String, dynamic>{'valueInt': valueInt}),
      ),
    );
    return Setting.fromJson(body['setting'] as Map<String, dynamic>? ?? body);
  }

  @override
  Future<Census> census({required String rootLabel, required String bundle}) async {
    final body = await _send(
      () => _client.post(
        _uri('/api/censuses/preview'),
        headers: _headers,
        body: jsonEncode(<String, dynamic>{'rootLabel': rootLabel, 'bundle': bundle}),
      ),
    );
    return Census.fromJson(body['census'] as Map<String, dynamic>? ?? body);
  }

  @override
  Future<List<SavedCensus>> listCensuses({int limit = 0}) async {
    final body = await _send(
      () => _client.get(
        _uri('/api/censuses', limit > 0 ? {'limit': '$limit'} : null),
        headers: _headers,
      ),
    );
    final list = body['censuses'] as List<dynamic>? ?? <dynamic>[];
    return list
        .map((c) => SavedCensus.fromJson(c as Map<String, dynamic>))
        .toList(growable: false);
  }

  @override
  Future<SavedCensus> getCensus(int id) async {
    final body = await _send(
      () => _client.get(_uri('/api/censuses/$id'), headers: _headers),
    );
    return SavedCensus.fromJson(body);
  }

  @override
  Future<SavedCensus> createCensus(CensusDraft draft) async {
    final body = await _send(
      () => _client.post(
        _uri('/api/censuses'),
        headers: _headers,
        body: jsonEncode(draft.toJson()),
      ),
    );
    return SavedCensus.fromJson(body);
  }

  /// Runs one request and returns its decoded object, or throws an
  /// [ApiException] carrying the service's field errors.
  ///
  /// A transport failure is reported as unreachable rather than as a status,
  /// because the two mean different things to the person looking at the screen:
  /// one says the request was refused, the other says the service is not
  /// running.
  Future<Map<String, dynamic>> _send(
    Future<http.Response> Function() request,
  ) async {
    late final http.Response response;
    try {
      response = await request();
    } on http.ClientException catch (e) {
      throw ApiException.unreachable('The census service did not answer: ${e.message}');
    } on FormatException catch (e) {
      throw ApiException.unreachable(
        'The census service address is not usable: ${e.message}',
      );
    }

    final decoded = _decode(response);
    if (response.statusCode >= 200 && response.statusCode < 300) {
      return decoded;
    }
    throw ApiException(response.statusCode, _fieldErrors(decoded));
  }

  Map<String, dynamic> _decode(http.Response response) {
    if (response.body.isEmpty) {
      return <String, dynamic>{};
    }
    try {
      final decoded = jsonDecode(response.body);
      return decoded is Map<String, dynamic> ? decoded : <String, dynamic>{};
    } on FormatException {
      return <String, dynamic>{};
    }
  }

  /// Reads the `{"errors":{...}}` envelope every non-2xx response carries. A
  /// response without one still produces a message, so a failure is never shown
  /// as a blank.
  Map<String, String> _fieldErrors(Map<String, dynamic> body) {
    final errors = body['errors'];
    if (errors is Map<String, dynamic> && errors.isNotEmpty) {
      return errors.map((k, v) => MapEntry(k, '$v'));
    }
    return <String, String>{'request': 'The request could not be completed.'};
  }
}
