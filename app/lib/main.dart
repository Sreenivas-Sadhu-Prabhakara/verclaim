import 'package:flutter/material.dart';

import 'data/api_client.dart';
import 'data/demo_api_client.dart';
import 'data/http_api_client.dart';
import 'screens/catalogue_screen.dart';
import 'screens/census_screen.dart';
import 'screens/kept_screen.dart';
import 'theme.dart';

/// Whether this build is the browser demonstration.
///
/// The published page is compiled with `--dart-define=DEMO=true` and runs
/// against [DemoApiClient]; every other build talks to the Go service. The
/// screens above this line are identical either way.
const bool isDemoBuild = bool.fromEnvironment('DEMO');

/// The client this build uses.
ApiClient defaultApiClient() => isDemoBuild ? DemoApiClient() : HttpApiClient();

void main() => runApp(VerclaimApp(client: defaultApiClient()));

/// The app: a census to take, the catalogue it is taken against, and the
/// censuses that were kept.
class VerclaimApp extends StatelessWidget {
  const VerclaimApp({required this.client, super.key});

  final ApiClient client;

  @override
  Widget build(BuildContext context) {
    return MaterialApp(
      title: 'verclaim',
      debugShowCheckedModeBanner: false,
      theme: buildTheme(lightPalette),
      darkTheme: buildTheme(darkPalette),
      builder: (context, child) {
        final palette =
            Theme.of(context).brightness == Brightness.dark ? darkPalette : lightPalette;
        return AppTheme(palette: palette, child: child ?? const SizedBox.shrink());
      },
      home: HomePage(client: client),
    );
  }
}

/// The three screens, kept alive side by side so switching away from a
/// half-pasted bundle does not throw it away.
class HomePage extends StatefulWidget {
  const HomePage({required this.client, super.key});

  final ApiClient client;

  @override
  State<HomePage> createState() => _HomePageState();
}

class _HomePageState extends State<HomePage> {
  int _tab = 0;

  /// Bumped whenever a catalogue entry or a setting is written. The census
  /// screen watches it and clears any table on screen, so a census is never
  /// left standing under a catalogue that has since changed.
  int _catalogueRevision = 0;

  /// Bumped whenever a census is kept, so the list reloads.
  int _keptRevision = 0;

  @override
  Widget build(BuildContext context) {
    final screens = <Widget>[
      CensusScreen(
        client: widget.client,
        catalogueRevision: _catalogueRevision,
        onSaved: () => setState(() => _keptRevision++),
      ),
      CatalogueScreen(
        client: widget.client,
        onChanged: () => setState(() => _catalogueRevision++),
      ),
      KeptScreen(client: widget.client, revision: _keptRevision),
    ];

    return Scaffold(
      body: SafeArea(child: IndexedStack(index: _tab, children: screens)),
      bottomNavigationBar: NavigationBar(
        selectedIndex: _tab,
        onDestinationSelected: (i) => setState(() => _tab = i),
        destinations: const <NavigationDestination>[
          NavigationDestination(
            icon: Icon(Icons.table_rows_outlined),
            selectedIcon: Icon(Icons.table_rows),
            label: 'Take a census',
          ),
          NavigationDestination(
            icon: Icon(Icons.menu_book_outlined),
            selectedIcon: Icon(Icons.menu_book),
            label: 'Catalogue',
          ),
          NavigationDestination(
            icon: Icon(Icons.inventory_2_outlined),
            selectedIcon: Icon(Icons.inventory_2),
            label: 'Kept',
          ),
        ],
      ),
    );
  }
}
