# language: en
Feature: Carga de datos para regresión lineal
  Como desarrollador
  Quiero ingresar pares de horas y notas
  Para analizar el rendimiento académico

  Scenario: Carga exitosa desde CSV
    Given un archivo "estudiantes.csv" con 4 filas y columnas "horas,nota"
    When el usuario ejecuta la carga del archivo
    Then el sistema carga 4 observaciones
    And muestra la tabla de datos cargados

  Scenario: Datos insuficientes
    Given un archivo CSV con solo 1 observación
    When el sistema calcula el modelo
    Then el sistema muestra "se requieren al menos 2 observaciones"

  Scenario: Valores no numéricos
    Given un archivo CSV con el valor "abc" en la columna "horas"
    When el usuario ejecuta la carga
    Then el sistema reporta la fila y columna inválida
    And no realiza ningún cálculo

  Scenario: Varianza nula en X
    Given un conjunto de datos donde todos los valores de X son iguales
    When el sistema calcula el modelo
    Then el sistema informa "Σ(X-X̄)² = 0, no se puede calcular la pendiente"
