import 'package:flutter/material.dart';

import '../theme.dart';

/// The one way this app reports a request it could not complete.
///
/// It shows the service's own words rather than a generic message, because a
/// message that does not say which field was wrong leaves the reader guessing.
class ErrorPanel extends StatelessWidget {
  const ErrorPanel({required this.message, super.key});

  final String message;

  @override
  Widget build(BuildContext context) {
    final palette = AppTheme.of(context);
    return Padding(
      padding: const EdgeInsets.symmetric(vertical: 8),
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: <Widget>[
          Icon(Icons.error_outline, size: 18, color: palette.errorText),
          const SizedBox(width: 8),
          Expanded(child: Text(message, style: TextStyle(color: palette.errorText))),
        ],
      ),
    );
  }
}
