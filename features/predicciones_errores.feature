# language: en
Feature: Predicción y error cuadrático

  Scenario: Predicciones sobre los datos de entrenamiento
    Given la recta Ŷ = 0.5 + 2.2·X
    When el sistema predice para X = [1, 2, 3, 4]
    Then las predicciones son [2.7, 4.9, 7.1, 9.3]
    And los errores son [0.3, 0.1, -1.1, 0.7]
    And los errores al cuadrado son [0.09, 0.01, 1.21, 0.49]
    And la suma de errores es 0

  Scenario: Predicción para un valor nuevo
    Given la recta Ŷ = 0.5 + 2.2·X
    When el usuario solicita predecir con X = 5
    Then el sistema retorna 11.5
