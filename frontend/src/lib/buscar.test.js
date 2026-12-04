// Pruebas de la búsqueda global: índice, orden por coincidencia, acentos y topes por tipo.
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-03

import { describe, expect, it } from 'vitest';
import { buscar, crearIndice } from './buscar.js';

const indice = crearIndice({
  grupos: [{ Label: 'Panel SP500', Links: [{ Label: 'Screening', Href: 'panel-screening.html' }, { Label: 'Empresas', Href: 'panel-empresas.html' }] }],
  empresas: [
    { simbolo: 'AAPL', nombre: 'Apple Inc.', sector: 'Tecnología' },
    { simbolo: 'MSFTX', nombre: 'Otra empresa', sector: 'Energía' },
    { simbolo: 'MSFT', nombre: 'Microsoft', sector: 'Tecnología' },
  ],
  gestores: [{ slug: 'warren-buffett', persona: 'Warren Buffett', nombre: 'Berkshire Hathaway' }],
});

describe('buscar', () => {
  it('sin consulta lista solo las secciones', () => {
    expect(buscar(indice, '').map((e) => e.titulo)).toEqual(['Screening', 'Empresas']);
  });

  it('el símbolo exacto va antes que los que solo empiezan igual', () => {
    expect(buscar(indice, 'msft').map((e) => e.titulo)).toEqual(['MSFT', 'MSFTX']);
  });

  it('ignora mayúsculas y acentos y busca en el nombre', () => {
    expect(buscar(indice, 'TECNOLOGIA')).toEqual([]);
    expect(buscar(indice, 'micro').map((e) => e.titulo)).toEqual(['MSFT']);
    expect(buscar(indice, 'berkshire')[0]).toMatchObject({ tipo: 'gestor', href: 'panel-cartera.html#warren-buffett' });
  });

  it('agrupa por tipo: secciones, empresas y gestores', () => {
    const r = buscar(indice, 'e');
    const tipos = r.map((e) => e.tipo);
    expect(tipos).toEqual([...tipos].sort((a, b) => ['seccion', 'empresa', 'gestor'].indexOf(a) - ['seccion', 'empresa', 'gestor'].indexOf(b)));
  });
});
