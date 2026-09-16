import '../domain/models.dart';

/// Everything the screens need from the service, declared once.
///
/// There are two implementations behind this one interface: [HttpApiClient],
/// which talks to the Go binary on localhost, and [DemoApiClient], which is an
/// in-memory Dart implementation carrying the same catalogue as
/// db/seed/reference.sql and the same sample repository as db/seed/demo.sql.
/// The screens are identical in both; nothing above this line knows which one
/// it has.
abstract class ApiClient {
  /// The catalogue, ordered by code. Retired entries are included only when
  /// [includeRetired] is true.
  Future<List<Site>> listSites({bool includeRetired = false});

  /// Replaces the editable fields of one catalogue entry. The write marks the
  /// row as somebody's own, permanently: the next reference seed will not touch
  /// it again, and nothing anywhere sets a row back to a shipped default.
  Future<Site> updateSite(String code, SiteUpdate update);

  /// Retires or restores one catalogue entry. Retiring is how an entry is taken
  /// out of use; deleting it would only invite the next reference seed to put
  /// it back.
  Future<Site> setSiteActive(String code, {required bool active});

  /// The census's operational settings, ordered by key.
  Future<List<Setting>> listSettings();

  /// Replaces one setting's value and marks the row as somebody's own.
  Future<Setting> updateSetting(String key, int valueInt);

  /// Takes a census of a bundle. Nothing is saved.
  Future<Census> census({required String rootLabel, required String bundle});

  /// Saved censuses, newest first, without their rows. A [limit] of zero means
  /// the service's own default.
  Future<List<SavedCensus>> listCensuses({int limit = 0});

  /// One saved census with its rows.
  Future<SavedCensus> getCensus(int id);

  /// Saves a census of a repository.
  Future<SavedCensus> createCensus(CensusDraft draft);
}

/// A request the service refused.
///
/// [fieldErrors] is the service's own `{"errors":{"field":"message"}}` body, so
/// a form can put each message against the input that caused it instead of
/// showing one lump of text. [statusCode] is 0 when the request never reached
/// the service at all.
class ApiException implements Exception {
  ApiException(this.statusCode, this.fieldErrors);

  /// A failure that is nobody's field: the service could not be reached.
  ApiException.unreachable(String message)
      : statusCode = 0,
        fieldErrors = <String, String>{'request': message};

  final int statusCode;
  final Map<String, String> fieldErrors;

  /// Whether the service could not be reached at all.
  bool get isUnreachable => statusCode == 0;

  /// The message for [field], or null if that field was not the problem.
  String? forField(String field) => fieldErrors[field];

  /// Every message, in a stable order, for a summary line.
  @override
  String toString() {
    final keys = fieldErrors.keys.toList()..sort();
    return keys.map((k) => '${fieldErrors[k]}').join(' ');
  }
}
