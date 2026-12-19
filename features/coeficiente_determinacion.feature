# language: en
Feature: Coeficiente de determinación

  Scenario: Cálculo de SCE, SCT y R²
    Given los datos y la recta Ŷ = 0.5 + 2.2·X
    When el sistema calcula las métricas de ajuste
    Then SCE es 1.80
    And SCT es 26
    And R² es 0.9308 con tolerancia de 0.0001
    And MSE es 0.45

  Scenario: Ajuste perfecto
    Given un conjunto de puntos perfectamente colineales
    When el sistema calcula R²
    Then R² es 1.0
    And SCE es 0

  Scenario: Variable Y constante
    Given que todos los valores de Y son iguales
    When el sistema calcula R²
    Then informa "R² no definido (SCT = 0)"
