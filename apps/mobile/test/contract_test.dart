import 'dart:io';

import 'package:clutch_mobile/models/session.dart';
import 'package:clutch_mobile/models/tournament.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:yaml/yaml.dart';

/// Los modelos de la app están escritos a mano; esta prueba exige que cada
/// campo que leen exista en el contrato de la API, y que sea obligatorio (la
/// app no maneja nulos en esos campos).
final _spec = loadYaml(File('../../services/api/openapi.yaml').readAsStringSync()) as YamlMap;

void expectFields(String schema, List<String> fields) {
  final s = _spec['components']['schemas'][schema] as YamlMap?;
  expect(s, isNotNull, reason: 'falta el schema $schema en openapi.yaml');
  final props = (s!['properties'] as YamlMap).keys.toSet();
  final required = (s['required'] as YamlList? ?? YamlList()).toSet();
  for (final f in fields) {
    expect(props, contains(f), reason: '$schema no tiene el campo $f');
    expect(required, contains(f), reason: '$schema.$f no es obligatorio');
  }
}

void main() {
  test('Session matches the contract', () => expectFields('Session', Session.fields));
  test('Me matches the contract', () => expectFields('User', Me.fields));
  test('Tournament matches the contract', () => expectFields('Tournament', Tournament.fields));
  test('Registration matches the contract', () => expectFields('Registration', Registration.fields));
}
