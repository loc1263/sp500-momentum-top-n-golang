// Arranque de Alpine, solo en las páginas que lo usan (ficha de empresa y Lab): registra sus componentes y lo inicia.
// chart.js deja window.initCharts, que los gráficos del Lab llaman desde x-effect.
//
// Fecha: 2026-11-27

import Alpine from 'alpinejs';
import './chart.js';
import lab from './lab.js';
import empresa from './empresa.js';

window.Alpine = Alpine;
Alpine.data('lab', lab);
Alpine.data('empresa', empresa);
Alpine.start();
