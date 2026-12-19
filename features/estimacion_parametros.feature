# language: en
Feature: Estimación de parámetros por MCO

  Scenario: Cálculo de la pendiente
    Given Sxy = 11 y Sxx = 5
    When el sistema calcula β₁
    Then β₁ es 2.2
    And se interpreta "por cada hora de estudio, la nota aumenta en promedio 2.2 puntos"

  Scenario: Cálculo del intercepto
    Given β₁ = 2.2, X̄ = 2.5 y Ȳ = 6.0
    When el sistema calcula β₀
    Then β₀ es 0.5
    And se interpreta "con 0 horas de estudio, la nota estimada es 0.5"
