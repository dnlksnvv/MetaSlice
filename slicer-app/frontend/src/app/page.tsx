'use client';

import { useRef, useState, useEffect } from 'react';
import Script from 'next/script';

declare global {
  interface Window {
    gcodeViewer: any;
    StlViewer: any;
    THREE: any;
  }
}

interface SlicerConfig {
  'hot-end-temperature': number;
  'bed-temperature': number;
  'bed-width': number;
  'bed-depth': number;
  'extrusion-width': number;
  'filament-diameter': number;
  'layer-thickness': number;
  'extrusion-multiplier': number;
  'layer-speed': number;
  'move-speed': number;
  'number-top-layers': number;
  'number-bottom-layers': number;
  'brim-count': number;
  'skirt-count': number;
  'support-enabled': boolean;
}

export default function Home() {
  const [stlFile, setStlFile] = useState<File | null>(null);
  const [gcodeFile, setGcodeFile] = useState<File | null>(null);
  const [gcode, setGcode] = useState<string>('');
  const [isSlicing, setIsSlicing] = useState(false);
  const [isLoading, setIsLoading] = useState(false);
  const [librariesLoaded, setLibrariesLoaded] = useState(false);
  const [isSidebarOpen, setIsSidebarOpen] = useState(false);
  const [isDragging, setIsDragging] = useState(false);
  const [showPreviewModels, setShowPreviewModels] = useState(false);
  const [isPreviewButtonAnimated, setIsPreviewButtonAnimated] = useState(true);
  const previewRef = useRef<HTMLDivElement>(null);
  const rendererRef = useRef<any>(null);
  const fileInputRef = useRef<HTMLInputElement>(null);

  const [config, setConfig] = useState<SlicerConfig>({
    'hot-end-temperature': 200,
    'bed-temperature': 60,
    'bed-width': 200,
    'bed-depth': 200,
    'extrusion-width': 400,
    'filament-diameter': 1750,
    'layer-thickness': 200,
    'extrusion-multiplier': 100,
    'layer-speed': 50,
    'move-speed': 110,
    'number-top-layers': 3,
    'number-bottom-layers': 3,
    'brim-count': 3,
    'skirt-count': 3,
    'support-enabled': false,
  });

  // Загрузка настроек
  useEffect(() => {
    const saved = localStorage.getItem('SlicerA-settings');
    if (saved) {
      try {
        setConfig(JSON.parse(saved));
      } catch (e) {
        console.error('Ошибка загрузки настроек:', e);
      }
    }
  }, []);

  // Проверка библиотек
  useEffect(() => {
    const check = () => {
      const win = window as any;
      if (win.StlViewer && win.THREE && win.gcodeViewer) {
        console.log('✅ Библиотеки загружены');
        setLibrariesLoaded(true);
      } else {
        setTimeout(check, 100);
      }
    };
    setTimeout(check, 500);
  }, []);

  // Анимация кнопки тестовых моделей при загрузке
  useEffect(() => {
    const timer = setTimeout(() => {
      setIsPreviewButtonAnimated(false);
    }, 2000);
    return () => clearTimeout(timer);
  }, []);

  const updateConfig = (key: keyof SlicerConfig, value: number | boolean) => {
    const newConfig = { ...config, [key]: value };
    setConfig(newConfig);
    localStorage.setItem('SlicerA-settings', JSON.stringify(newConfig));
  };

  // Парсинг параметров из G-code
  const parseGcodeSettings = (gcodeText: string) => {
    const lines = gcodeText.split('\n');
    const newConfig = { ...config };
    
    lines.forEach(line => {
      const trimmed = line.trim();
      
      // Температура сопла (M104 или M109)
      if (trimmed.startsWith('M104') || trimmed.startsWith('M109')) {
        const match = trimmed.match(/S(\d+(\.\d+)?)/);
        if (match) newConfig['hot-end-temperature'] = parseFloat(match[1]);
      }
      
      // Температура стола (M140 или M190)
      if (trimmed.startsWith('M140') || trimmed.startsWith('M190')) {
        const match = trimmed.match(/S(\d+(\.\d+)?)/);
        if (match) newConfig['bed-temperature'] = parseFloat(match[1]);
      }
      
      // Скорость печати (M220 или F в G1)
      if (trimmed.startsWith('M220')) {
        const match = trimmed.match(/S(\d+(\.\d+)?)/);
        if (match) {
          const percent = parseFloat(match[1]);
          if (percent !== 100) {
            newConfig['layer-speed'] = Math.round((newConfig['layer-speed'] * percent) / 100);
          }
        }
      }
      
      // Экструзия (M221)
      if (trimmed.startsWith('M221')) {
        const match = trimmed.match(/S(\d+(\.\d+)?)/);
        if (match) newConfig['extrusion-multiplier'] = parseFloat(match[1]);
      }
    });
    
    setConfig(newConfig);
    localStorage.setItem('SlicerA-settings', JSON.stringify(newConfig));
    console.log('📊 Параметры из G-code загружены:', newConfig);
  };

  // Обработка файла (универсальная)
  const handleFile = (file: File) => {
    const fileName = file.name.toLowerCase();
    
    if (fileName.endsWith('.stl')) {
      setStlFile(file);
      setGcode('');
      setGcodeFile(null);
      loadStlPreview(file);
    } else if (fileName.endsWith('.gcode') || fileName.endsWith('.gco')) {
      setGcodeFile(file);
      setStlFile(null);
      
      // Читаем G-code и парсим параметры
      const reader = new FileReader();
      reader.onload = (e) => {
        const gcodeText = e.target?.result as string;
        parseGcodeSettings(gcodeText);
        loadGcodePreview(file);
      };
      reader.readAsText(file);
    } else {
      alert('Пожалуйста, выберите STL или G-code файл');
    }
  };

  // Drag & Drop обработчики
  const handleDragEnter = (e: React.DragEvent) => {
    e.preventDefault();
    e.stopPropagation();
    setIsDragging(true);
  };

  const handleDragLeave = (e: React.DragEvent) => {
    e.preventDefault();
    e.stopPropagation();
    setIsDragging(false);
  };

  const handleDragOver = (e: React.DragEvent) => {
    e.preventDefault();
    e.stopPropagation();
  };

  const handleDrop = (e: React.DragEvent) => {
    e.preventDefault();
    e.stopPropagation();
    setIsDragging(false);
    
    const files = e.dataTransfer.files;
    if (files && files.length > 0) {
      handleFile(files[0]);
    }
  };

  // Клик по области загрузки
  const handleDropzoneClick = () => {
    fileInputRef.current?.click();
  };

  // Загрузка тестовой модели
  const loadPreviewModel = async (filename: string) => {
    try {
      setShowPreviewModels(false);
      setIsLoading(true);
      
      console.log('🎯 Загрузка тестовой модели:', filename);
      
      const response = await fetch(`/preview-models/${filename}`);
      if (!response.ok) {
        throw new Error(`HTTP error! status: ${response.status}`);
      }
      
      const blob = await response.blob();
      const file = new File([blob], filename, { type: blob.type });
      
      console.log('✅ Тестовая модель загружена:', file.name, file.size, 'байт');
      
      handleFile(file);
    } catch (error) {
      console.error('❌ Ошибка загрузки тестовой модели:', error);
      setIsLoading(false);
      alert('Не удалось загрузить тестовую модель');
    }
  };

  const handleFileInputChange = (e: React.ChangeEvent<HTMLInputElement>) => {
    const file = e.target.files?.[0];
    if (file) {
      handleFile(file);
    }
  };

  const loadStlPreview = async (file: File) => {
    const win = window as any;
    if (!previewRef.current || !librariesLoaded || !win.StlViewer) return;
    
    setIsLoading(true);
    const reader = new FileReader();
    reader.onload = (e) => {
      if (previewRef.current && win.StlViewer) {
        while (previewRef.current.firstChild) {
          previewRef.current.removeChild(previewRef.current.firstChild);
        }
        if (rendererRef.current) rendererRef.current = null;
        
        try {
          new win.StlViewer(previewRef.current, {
            models: [{ id: 0, filename: e.target?.result as string, color: '#6366f1' }],
            canvas_width: '100%',
            canvas_height: previewRef.current.clientHeight,
          });
          setIsLoading(false);
        } catch (err) {
          console.error('Ошибка STL:', err);
          setIsLoading(false);
        }
      }
    };
    reader.readAsDataURL(file);
  };

  const loadGcodePreview = async (file: File) => {
    if (!previewRef.current || !window.gcodeViewer) return;
    
    setIsLoading(true);
    const reader = new FileReader();
    reader.onload = (e) => {
      const gcodeText = e.target?.result as string;
      if (previewRef.current && window.gcodeViewer) {
        while (previewRef.current.firstChild) {
          previewRef.current.removeChild(previewRef.current.firstChild);
        }
        if (rendererRef.current) rendererRef.current = null;

        const renderer = new window.gcodeViewer.GCodeRenderer(
          gcodeText,
          previewRef.current.clientWidth,
          previewRef.current.clientHeight,
          new window.gcodeViewer.Color(0xf8fafc)
        );
        renderer.colorizer = new window.gcodeViewer.SimpleColorizer(
          new window.gcodeViewer.Color('#6366f1')
        );
        previewRef.current.appendChild(renderer.element());
        renderer.render().then(() => {
          rendererRef.current = renderer;
          setIsLoading(false);
        });
      }
    };
    reader.readAsText(file);
  };

  const handleSlice = async () => {
    if (!stlFile) return;
    
    setIsSlicing(true);
    setIsLoading(true);

    const reader = new FileReader();
    reader.onload = async () => {
      try {
        const base64Data = reader.result as string;
        const backendConfig = {
          ...config,
          'initial-bed-temperature': config['bed-temperature'],
          'initial-hot-end-temperature': config['hot-end-temperature'],
          'initial-layer-speed': Math.min(config['layer-speed'] / 2, 25),
          'initial-layer-thickness': Math.min(config['layer-thickness'] / 2, 100),
        };

        const response = await fetch(
          `/api/slice?options=${encodeURIComponent(JSON.stringify(backendConfig))}`,
          {
            method: 'POST',
            headers: { 'Content-Type': 'application/octet-stream' },
            body: base64Data,
          }
        );

        if (!response.ok) {
          const error = await response.json();
          throw new Error(error.error || 'Ошибка слайсинга');
        }

        const gcodeText = await response.text();
        setGcode(gcodeText);

        if (previewRef.current && window.gcodeViewer) {
          while (previewRef.current.firstChild) {
            previewRef.current.removeChild(previewRef.current.firstChild);
          }
          if (rendererRef.current) rendererRef.current = null;

          const renderer = new window.gcodeViewer.GCodeRenderer(
            gcodeText,
            previewRef.current.clientWidth,
            previewRef.current.clientHeight,
            new window.gcodeViewer.Color(0xf8fafc)
          );
          renderer.colorizer = new window.gcodeViewer.SimpleColorizer(
            new window.gcodeViewer.Color('#6366f1')
          );
          previewRef.current.appendChild(renderer.element());
          renderer.render().then(() => {
            rendererRef.current = renderer;
          });
        }
      } catch (error) {
        console.error('Ошибка:', error);
        alert(`Ошибка: ${error instanceof Error ? error.message : 'Неизвестная ошибка'}`);
      } finally {
        setIsSlicing(false);
        setIsLoading(false);
      }
    };
    reader.readAsDataURL(stlFile);
  };

  const handleSaveGcode = () => {
    if (!gcode) return;
    const blob = new Blob([gcode], { type: 'text/plain' });
    const url = URL.createObjectURL(blob);
    const a = document.createElement('a');
    a.href = url;
    a.download = stlFile?.name.replace('.stl', '.gcode') || 'output.gcode';
    a.click();
    URL.revokeObjectURL(url);
  };

  return (
    <>
      <Script src="/script/viewstl/build/three.min.js" strategy="beforeInteractive" />
      <Script src="/script/viewstl/build/OrbitControls.js" strategy="beforeInteractive" />
      <Script src="/script/viewstl/build/webgl_detector.js" strategy="beforeInteractive" />
      <Script src="/script/viewstl/build/stl_viewer.min.js" strategy="beforeInteractive" />
      <Script src="/script/gcode-viewer/gcode-viewer.min.js" strategy="beforeInteractive" />

      <div className="flex h-screen bg-gradient-to-br from-slate-50 via-blue-50 to-indigo-50 overflow-hidden">
        {/* Sidebar */}
        <aside
          className={`${
            isSidebarOpen ? 'translate-x-0' : '-translate-x-full'
          } lg:translate-x-0 fixed lg:relative inset-y-0 left-0 z-50 w-80 bg-white/90 backdrop-blur-xl border-r border-gray-200/50 shadow-2xl transition-transform duration-300 flex flex-col`}
        >
          {/* Sidebar Header */}
          <div className="p-6 border-b border-gray-200/50">
            <div className="flex items-center justify-between">
              <div className="flex items-center space-x-3">
                <div className="w-10 h-10 rounded-xl bg-gradient-to-br from-indigo-600 to-purple-600 flex items-center justify-center shadow-lg">
                  <span className="text-white text-lg font-bold">M</span>
                </div>
                <div>
                  <h2 className="text-lg font-bold bg-gradient-to-r from-indigo-600 to-purple-600 bg-clip-text text-transparent">
                    MetaSlicer
                  </h2>
                  <p className="text-xs text-gray-500">Настройки печати</p>
                </div>
              </div>
              <button
                onClick={() => setIsSidebarOpen(false)}
                className="lg:hidden p-2 hover:bg-gray-100 rounded-lg transition-colors"
              >
                <svg className="w-5 h-5 text-gray-600" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                  <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M6 18L18 6M6 6l12 12" />
                </svg>
              </button>
            </div>
          </div>

          {/* Settings */}
          <div className="flex-1 overflow-y-auto p-6 space-y-4">
            {/* Температура */}
            <div className="space-y-3">
              <h3 className="text-sm font-semibold text-gray-700 uppercase tracking-wider">Температура</h3>
              <div className="space-y-3">
                <div>
                  <label className="block text-sm text-gray-600 mb-1.5">Сопло (°C)</label>
                  <input
                    type="number"
                    value={config['hot-end-temperature']}
                    onChange={(e) => updateConfig('hot-end-temperature', Number(e.target.value))}
                    className="w-full px-4 py-2.5 bg-white border border-gray-200 rounded-xl focus:ring-2 focus:ring-indigo-500 focus:border-transparent transition-all"
                  />
                </div>
                <div>
                  <label className="block text-sm text-gray-600 mb-1.5">Стол (°C)</label>
                  <input
                    type="number"
                    value={config['bed-temperature']}
                    onChange={(e) => updateConfig('bed-temperature', Number(e.target.value))}
                    className="w-full px-4 py-2.5 bg-white border border-gray-200 rounded-xl focus:ring-2 focus:ring-indigo-500 focus:border-transparent transition-all"
                  />
                </div>
              </div>
            </div>

            {/* Размеры стола */}
            <div className="space-y-3">
              <h3 className="text-sm font-semibold text-gray-700 uppercase tracking-wider">Размеры стола</h3>
              <div className="grid grid-cols-2 gap-3">
                <div>
                  <label className="block text-sm text-gray-600 mb-1.5">Ширина (мм)</label>
                  <input
                    type="number"
                    value={config['bed-width']}
                    onChange={(e) => updateConfig('bed-width', Number(e.target.value))}
                    className="w-full px-4 py-2.5 bg-white border border-gray-200 rounded-xl focus:ring-2 focus:ring-indigo-500 focus:border-transparent transition-all"
                  />
                </div>
                <div>
                  <label className="block text-sm text-gray-600 mb-1.5">Глубина (мм)</label>
                  <input
                    type="number"
                    value={config['bed-depth']}
                    onChange={(e) => updateConfig('bed-depth', Number(e.target.value))}
                    className="w-full px-4 py-2.5 bg-white border border-gray-200 rounded-xl focus:ring-2 focus:ring-indigo-500 focus:border-transparent transition-all"
                  />
                </div>
              </div>
            </div>

            {/* Экструзия */}
            <div className="space-y-3">
              <h3 className="text-sm font-semibold text-gray-700 uppercase tracking-wider">Экструзия</h3>
              <div className="space-y-3">
                <div>
                  <label className="block text-sm text-gray-600 mb-1.5">Диаметр сопла (мм)</label>
                  <input
                    type="number"
                    step="0.1"
                    value={config['extrusion-width'] / 1000}
                    onChange={(e) => updateConfig('extrusion-width', Number(e.target.value) * 1000)}
                    className="w-full px-4 py-2.5 bg-white border border-gray-200 rounded-xl focus:ring-2 focus:ring-indigo-500 focus:border-transparent transition-all"
                  />
                </div>
                <div>
                  <label className="block text-sm text-gray-600 mb-1.5">Диаметр филамента (мм)</label>
                  <input
                    type="number"
                    step="0.05"
                    value={config['filament-diameter'] / 1000}
                    onChange={(e) => updateConfig('filament-diameter', Number(e.target.value) * 1000)}
                    className="w-full px-4 py-2.5 bg-white border border-gray-200 rounded-xl focus:ring-2 focus:ring-indigo-500 focus:border-transparent transition-all"
                  />
                </div>
                <div>
                  <label className="block text-sm text-gray-600 mb-1.5">Высота слоя (мм)</label>
                  <input
                    type="number"
                    step="0.05"
                    value={config['layer-thickness'] / 1000}
                    onChange={(e) => updateConfig('layer-thickness', Number(e.target.value) * 1000)}
                    className="w-full px-4 py-2.5 bg-white border border-gray-200 rounded-xl focus:ring-2 focus:ring-indigo-500 focus:border-transparent transition-all"
                  />
                </div>
                <div>
                  <label className="block text-sm text-gray-600 mb-1.5">Множитель (%)</label>
                  <input
                    type="number"
                    value={config['extrusion-multiplier']}
                    onChange={(e) => updateConfig('extrusion-multiplier', Number(e.target.value))}
                    className="w-full px-4 py-2.5 bg-white border border-gray-200 rounded-xl focus:ring-2 focus:ring-indigo-500 focus:border-transparent transition-all"
                  />
                </div>
              </div>
            </div>

            {/* Скорость */}
            <div className="space-y-3">
              <h3 className="text-sm font-semibold text-gray-700 uppercase tracking-wider">Скорость</h3>
              <div className="space-y-3">
                <div>
                  <label className="block text-sm text-gray-600 mb-1.5">Печать (мм/с)</label>
                  <input
                    type="number"
                    value={config['layer-speed']}
                    onChange={(e) => updateConfig('layer-speed', Number(e.target.value))}
                    className="w-full px-4 py-2.5 bg-white border border-gray-200 rounded-xl focus:ring-2 focus:ring-indigo-500 focus:border-transparent transition-all"
                  />
                </div>
                <div>
                  <label className="block text-sm text-gray-600 mb-1.5">Перемещение (мм/с)</label>
                  <input
                    type="number"
                    value={config['move-speed']}
                    onChange={(e) => updateConfig('move-speed', Number(e.target.value))}
                    className="w-full px-4 py-2.5 bg-white border border-gray-200 rounded-xl focus:ring-2 focus:ring-indigo-500 focus:border-transparent transition-all"
                  />
                </div>
              </div>
            </div>

            {/* Слои */}
            <div className="space-y-3">
              <h3 className="text-sm font-semibold text-gray-700 uppercase tracking-wider">Слои</h3>
              <div className="grid grid-cols-2 gap-3">
                <div>
                  <label className="block text-sm text-gray-600 mb-1.5">Верхние</label>
                  <input
                    type="number"
                    value={config['number-top-layers']}
                    onChange={(e) => updateConfig('number-top-layers', Number(e.target.value))}
                    className="w-full px-4 py-2.5 bg-white border border-gray-200 rounded-xl focus:ring-2 focus:ring-indigo-500 focus:border-transparent transition-all"
                  />
                </div>
                <div>
                  <label className="block text-sm text-gray-600 mb-1.5">Нижние</label>
                  <input
                    type="number"
                    value={config['number-bottom-layers']}
                    onChange={(e) => updateConfig('number-bottom-layers', Number(e.target.value))}
                    className="w-full px-4 py-2.5 bg-white border border-gray-200 rounded-xl focus:ring-2 focus:ring-indigo-500 focus:border-transparent transition-all"
                  />
                </div>
                <div>
                  <label className="block text-sm text-gray-600 mb-1.5">Юбка</label>
                  <input
                    type="number"
                    value={config['brim-count']}
                    onChange={(e) => updateConfig('brim-count', Number(e.target.value))}
                    className="w-full px-4 py-2.5 bg-white border border-gray-200 rounded-xl focus:ring-2 focus:ring-indigo-500 focus:border-transparent transition-all"
                  />
                </div>
                <div>
                  <label className="block text-sm text-gray-600 mb-1.5">Контур</label>
                  <input
                    type="number"
                    value={config['skirt-count']}
                    onChange={(e) => updateConfig('skirt-count', Number(e.target.value))}
                    className="w-full px-4 py-2.5 bg-white border border-gray-200 rounded-xl focus:ring-2 focus:ring-indigo-500 focus:border-transparent transition-all"
                  />
                </div>
              </div>
            </div>

            {/* Поддержки */}
            <div className="pt-2">
              <label className="flex items-center space-x-3 cursor-pointer group">
                <div className="relative">
                  <input
                    type="checkbox"
                    checked={config['support-enabled']}
                    onChange={(e) => updateConfig('support-enabled', e.target.checked)}
                    className="sr-only peer"
                  />
                  <div className="w-11 h-6 bg-gray-200 peer-focus:outline-none peer-focus:ring-4 peer-focus:ring-indigo-300 rounded-full peer peer-checked:after:translate-x-full peer-checked:after:border-white after:content-[''] after:absolute after:top-[2px] after:left-[2px] after:bg-white after:border-gray-300 after:border after:rounded-full after:h-5 after:w-5 after:transition-all peer-checked:bg-indigo-600"></div>
                </div>
                <span className="text-sm font-medium text-gray-700">Включить поддержки</span>
              </label>
            </div>
          </div>
        </aside>

        {/* Main Content */}
        <main className="flex-1 flex flex-col overflow-hidden">
          {/* Top Bar */}
          <header className="bg-white/80 backdrop-blur-md border-b border-gray-200/50 px-4 md:px-6 py-4 flex items-center justify-between shadow-sm">
            <button
              onClick={() => setIsSidebarOpen(true)}
              className="lg:hidden p-2 hover:bg-gray-100 rounded-xl transition-colors"
            >
              <svg className="w-6 h-6 text-gray-700" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M4 6h16M4 12h16M4 18h16" />
              </svg>
            </button>

            <div className="hidden">
              <div className="w-8 h-8 rounded-lg bg-gradient-to-br from-indigo-600 to-purple-600 flex items-center justify-center">
                <span className="text-white text-sm font-bold">M</span>
              </div>
              <span className="font-semibold text-gray-800">MetaSlicer</span>
            </div>

            <div className="flex items-center space-x-2">
              <label className="cursor-pointer px-3 md:px-4 py-2.5 bg-gradient-to-r from-indigo-600 to-purple-600 text-white rounded-xl hover:shadow-lg hover:scale-105 transition-all duration-200 font-medium text-sm flex items-center space-x-2">
                <svg className="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                  <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M7 16a4 4 0 01-.88-7.903A5 5 0 1115.9 6L16 6a5 5 0 011 9.9M15 13l-3-3m0 0l-3 3m3-3v12" />
                </svg>
                <span className="hidden sm:inline">STL / G-code</span>
                <input 
                  ref={fileInputRef}
                  type="file" 
                  accept=".stl,.gcode,.gco" 
                  onChange={handleFileInputChange} 
                  className="hidden" 
                />
              </label>
              
              <button
                onClick={handleSlice}
                disabled={!stlFile || isSlicing}
                className="px-3 md:px-4 py-2.5 bg-gradient-to-r from-emerald-600 to-teal-600 text-white rounded-xl hover:shadow-lg hover:scale-105 transition-all duration-200 font-medium text-sm disabled:opacity-50 disabled:cursor-not-allowed disabled:hover:scale-100 flex items-center space-x-2"
              >
                <svg className="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                  <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M14 10l-2 1m0 0l-2-1m2 1v2.5M20 7l-2 1m2-1l-2-1m2 1v2.5M14 4l-2-1-2 1M4 7l2-1M4 7l2 1M4 7v2.5M12 21l-2-1m2 1l2-1m-2 1v-2.5M6 18l-2-1v-2.5M18 18l2-1v-2.5" />
                </svg>
                <span className="hidden sm:inline">{isSlicing ? 'Нарезка...' : 'Нарезать'}</span>
              </button>

              <button
                onClick={handleSaveGcode}
                disabled={!gcode}
                className="px-3 md:px-4 py-2.5 bg-gradient-to-r from-violet-600 to-purple-600 text-white rounded-xl hover:shadow-lg hover:scale-105 transition-all duration-200 font-medium text-sm disabled:opacity-50 disabled:cursor-not-allowed disabled:hover:scale-100 flex items-center space-x-2"
              >
                <svg className="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                  <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M4 16v1a3 3 0 003 3h10a3 3 0 003-3v-1m-4-4l-4 4m0 0l-4-4m4 4V4" />
                </svg>
                <span className="hidden sm:inline">Сохранить</span>
              </button>
            </div>
          </header>

          {/* Preview Area with Drag & Drop */}
          <div 
            className="flex-1 relative overflow-hidden"
            onDragEnter={handleDragEnter}
            onDragOver={handleDragOver}
            onDragLeave={handleDragLeave}
            onDrop={handleDrop}
          >
            <div ref={previewRef} className="w-full h-full bg-gradient-to-br from-slate-100 to-slate-200" />

            {/* Drag & Drop overlay */}
            {isDragging && (
              <div className="absolute inset-0 bg-indigo-600/20 backdrop-blur-sm border-4 border-dashed border-indigo-600 z-20 flex items-center justify-center">
                <div className="text-center space-y-4">
                  <div className="w-24 h-24 mx-auto bg-white rounded-3xl flex items-center justify-center shadow-2xl">
                    <svg className="w-12 h-12 text-indigo-600 animate-bounce" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                      <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M7 16a4 4 0 01-.88-7.903A5 5 0 1115.9 6L16 6a5 5 0 011 9.9M15 13l-3-3m0 0l-3 3m3-3v12" />
                    </svg>
                  </div>
                  <p className="text-2xl font-bold text-indigo-600">Отпустите файл</p>
                </div>
              </div>
            )}

            {/* Empty state - clickable */}
            {!stlFile && !gcodeFile && !isDragging && (
              <div 
                className="absolute inset-0 flex items-center justify-center cursor-pointer group hover:bg-black/5 transition-colors"
                onClick={handleDropzoneClick}
              >
                <div className="text-center space-y-6 pointer-events-none">
                  <div className="w-24 h-24 mx-auto bg-gradient-to-br from-indigo-100 to-purple-100 rounded-3xl flex items-center justify-center shadow-lg group-hover:scale-110 transition-transform">
                    <svg className="w-12 h-12 text-indigo-600" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                      <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M7 16a4 4 0 01-.88-7.903A5 5 0 1115.9 6L16 6a5 5 0 011 9.9M15 13l-3-3m0 0l-3 3m3-3v12" />
                    </svg>
                  </div>
                  <div>
                    <p className="text-xl font-semibold text-gray-700 group-hover:text-indigo-600 transition-colors">
                      Перетащите файл или нажмите
                    </p>
                    <p className="text-sm text-gray-500 mt-2">STL для слайсинга • G-code для просмотра</p>
                  </div>
                </div>
              </div>
            )}

            {/* Loading state */}
            {isLoading && (
              <div className="absolute inset-0 flex items-center justify-center bg-gradient-to-br from-blue-50/95 to-cyan-50/95 backdrop-blur-md z-10">
                <div className="text-center space-y-8">
                  {/* File loading animation */}
                  <div className="relative w-48 h-48 mx-auto">
                    {/* Cloud/Upload area */}
                    <div className="absolute top-8 left-1/2 -translate-x-1/2">
                      <svg className="w-32 h-32 text-blue-300" fill="currentColor" viewBox="0 0 24 24">
                        <path d="M19.35 10.04C18.67 6.59 15.64 4 12 4c-2.89 0-5.4 1.64-6.65 4.04A5.994 5.994 0 0 0 0 14c0 3.31 2.69 6 6 6h13c2.76 0 5-2.24 5-5 0-2.64-2.05-4.78-4.65-4.96z" />
                      </svg>
                    </div>

                    {/* Animated 3D cubes assembling */}
                    <div className="absolute top-20 left-1/2 -translate-x-1/2">
                      {[...Array(9)].map((_, i) => {
                        const row = Math.floor(i / 3);
                        const col = i % 3;
                        return (
                          <div
                            key={i}
                            className="absolute w-6 h-6 bg-gradient-to-br from-indigo-500 to-blue-600 rounded shadow-lg"
                            style={{
                              left: `${col * 24 - 24}px`,
                              top: `${row * 24}px`,
                              animation: `cubeAssemble 1.5s ease-in-out ${i * 0.1}s infinite`,
                              transformOrigin: 'center',
                            }}
                          />
                        );
                      })}
                    </div>

                    {/* Upload arrows */}
                    <div className="absolute bottom-8 left-1/2 -translate-x-1/2">
                      {[...Array(3)].map((_, i) => (
                        <svg
                          key={i}
                          className="absolute w-8 h-8 text-blue-500"
                          fill="none"
                          stroke="currentColor"
                          viewBox="0 0 24 24"
                          style={{
                            left: `${(i - 1) * 16}px`,
                            animation: `floatUp 2s ease-in-out ${i * 0.4}s infinite`,
                            opacity: 0.7,
                          }}
                        >
                          <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={3} d="M5 10l7-7m0 0l7 7m-7-7v18" />
                        </svg>
                      ))}
                    </div>

                    {/* Particle effects */}
                    <div className="absolute top-1/2 left-1/2 -translate-x-1/2 -translate-y-1/2">
                      {[...Array(8)].map((_, i) => {
                        const angle = (i / 8) * Math.PI * 2;
                        const x = Math.cos(angle) * 60;
                        const y = Math.sin(angle) * 60;
                        return (
                          <div
                            key={i}
                            className="absolute w-2 h-2 bg-blue-400 rounded-full"
                            style={{
                              left: `${x}px`,
                              top: `${y}px`,
                              animation: `pulse 2s ease-in-out ${i * 0.25}s infinite`,
                            }}
                          />
                        );
                      })}
                    </div>
                  </div>

                  {/* Text */}
                  <div className="space-y-2">
                    <p className="text-2xl font-bold bg-gradient-to-r from-blue-600 to-cyan-600 bg-clip-text text-transparent">
                      Загрузка модели
                    </p>
                    <div className="flex items-center justify-center space-x-2">
                      <div className="flex space-x-1">
                        {[...Array(3)].map((_, i) => (
                          <div
                            key={i}
                            className="w-2 h-2 bg-blue-600 rounded-full"
                            style={{
                              animation: `bounce 1.4s ease-in-out ${i * 0.2}s infinite`,
                            }}
                          />
                        ))}
                      </div>
                    </div>
                  </div>

                  {/* Progress hint */}
                  <p className="text-sm text-gray-600 animate-pulse">
                    Обработка и визуализация файла
                  </p>
                </div>
              </div>
            )}

            {/* Slicing animation */}
            {isSlicing && (
              <div className="absolute inset-0 flex items-center justify-center bg-gradient-to-br from-indigo-50/95 to-purple-50/95 backdrop-blur-md z-10">
                <div className="text-center space-y-8">
                  {/* 3D Printer animation */}
                  <div className="relative w-48 h-48 mx-auto">
                    {/* Build plate */}
                    <div className="absolute bottom-0 left-1/2 -translate-x-1/2 w-40 h-2 bg-gradient-to-r from-gray-400 to-gray-500 rounded-full shadow-lg" />
                    
                    {/* Layers being printed */}
                    <div className="absolute bottom-2 left-1/2 -translate-x-1/2 w-32 space-y-1">
                      {[...Array(8)].map((_, i) => (
                        <div
                          key={i}
                          className="h-2 bg-gradient-to-r from-indigo-400 to-purple-500 rounded-sm shadow-md"
                          style={{
                            width: `${100 - i * 8}%`,
                            marginLeft: `${i * 4}%`,
                            animation: `slideIn 0.8s ease-out ${i * 0.15}s backwards`,
                            opacity: 1 - i * 0.1,
                          }}
                        />
                      ))}
                    </div>

                    {/* Print head */}
                    <div 
                      className="absolute left-1/2 -translate-x-1/2 w-12 h-12 bg-gradient-to-br from-emerald-500 to-teal-600 rounded-lg shadow-2xl flex items-center justify-center"
                      style={{
                        top: '20px',
                        animation: 'bounce 2s ease-in-out infinite',
                      }}
                    >
                      <div className="w-2 h-6 bg-yellow-400 rounded-full shadow-lg animate-pulse" />
                    </div>

                    {/* Sparkles */}
                    <div className="absolute top-16 left-1/2 -translate-x-1/2">
                      {[...Array(3)].map((_, i) => (
                        <div
                          key={i}
                          className="absolute w-1.5 h-1.5 bg-yellow-400 rounded-full"
                          style={{
                            left: `${(i - 1) * 20}px`,
                            animation: `sparkle 1.5s ease-in-out ${i * 0.3}s infinite`,
                          }}
                        />
                      ))}
                    </div>
                  </div>

                  {/* Text */}
                  <div className="space-y-2">
                    <p className="text-2xl font-bold bg-gradient-to-r from-indigo-600 to-purple-600 bg-clip-text text-transparent">
                      Нарезка модели
                    </p>
                    <div className="flex items-center justify-center space-x-2">
                      <div className="flex space-x-1">
                        {[...Array(3)].map((_, i) => (
                          <div
                            key={i}
                            className="w-2 h-2 bg-indigo-600 rounded-full"
                            style={{
                              animation: `bounce 1.4s ease-in-out ${i * 0.2}s infinite`,
                            }}
                          />
                        ))}
                      </div>
                    </div>
                  </div>

                  {/* Progress hint */}
                  <p className="text-sm text-gray-600 animate-pulse">
                    Генерация G-code для 3D-печати
                  </p>
                </div>
              </div>
            )}
          </div>

          {/* Плавающая кнопка тестовых моделей */}
          <div className="fixed bottom-6 right-6 z-30">
            {/* Меню выбора моделей */}
            {showPreviewModels && (
              <div className="absolute bottom-16 right-0 mb-2 bg-white rounded-2xl shadow-2xl border border-gray-200 p-3 min-w-[280px] animate-in">
                <div className="mb-3 px-2">
                  <p className="text-xs font-semibold text-gray-500 uppercase tracking-wider">Тестовые модели</p>
                </div>
                <div className="space-y-1">
                  <button
                    onClick={() => loadPreviewModel('preview-1.stl')}
                    className="w-full flex items-center space-x-3 px-3 py-2.5 hover:bg-indigo-50 rounded-xl transition-colors group text-left"
                  >
                    <div className="w-10 h-10 bg-gradient-to-br from-indigo-100 to-purple-100 rounded-lg flex items-center justify-center group-hover:scale-110 transition-transform">
                      <svg className="w-5 h-5 text-indigo-600" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                        <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M20 7l-8-4-8 4m16 0l-8 4m8-4v10l-8 4m0-10L4 7m8 4v10M4 7v10l8 4" />
                      </svg>
                    </div>
                    <div className="flex-1">
                      <p className="text-sm font-medium text-gray-900">Preview Model 1</p>
                      <p className="text-xs text-gray-500">STL • 722 KB</p>
                    </div>
                  </button>
                  
                  <button
                    onClick={() => loadPreviewModel('preview-1.gcode')}
                    className="w-full flex items-center space-x-3 px-3 py-2.5 hover:bg-blue-50 rounded-xl transition-colors group text-left"
                  >
                    <div className="w-10 h-10 bg-gradient-to-br from-blue-100 to-cyan-100 rounded-lg flex items-center justify-center group-hover:scale-110 transition-transform">
                      <svg className="w-5 h-5 text-blue-600" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                        <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M9 12h6m-6 4h6m2 5H7a2 2 0 01-2-2V5a2 2 0 012-2h5.586a1 1 0 01.707.293l5.414 5.414a1 1 0 01.293.707V19a2 2 0 01-2 2z" />
                      </svg>
                    </div>
                    <div className="flex-1">
                      <p className="text-sm font-medium text-gray-900">Preview G-code 1</p>
                      <p className="text-xs text-gray-500">G-code • 641 KB</p>
                    </div>
                  </button>
                </div>
              </div>
            )}

            {/* Кнопка */}
            <button
              onClick={() => {
                setShowPreviewModels(!showPreviewModels);
                setIsPreviewButtonAnimated(false);
              }}
              className={`w-14 h-14 bg-gradient-to-br from-indigo-600 to-purple-600 text-white rounded-2xl shadow-2xl hover:shadow-3xl hover:scale-110 transition-all duration-200 flex items-center justify-center group relative ${
                isPreviewButtonAnimated ? 'animate-attention' : ''
              }`}
              title="Тестовые модели"
            >
              <svg className="w-6 h-6 group-hover:rotate-180 transition-transform duration-300" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M20 7l-8-4-8 4m16 0l-8 4m8-4v10l-8 4m0-10L4 7m8 4v10M4 7v10l8 4" />
              </svg>
              
              {/* Индикатор */}
              <span className={`absolute -top-1 -right-1 w-4 h-4 bg-emerald-500 rounded-full border-2 border-white flex items-center justify-center ${
                isPreviewButtonAnimated ? 'animate-ping-slow' : ''
              }`}>
                <span className="text-[8px] font-bold">2</span>
              </span>
            </button>
          </div>
        </main>

        {/* Overlay for mobile sidebar */}
        {isSidebarOpen && (
          <div
            className="fixed inset-0 bg-black/30 backdrop-blur-sm z-40 lg:hidden"
            onClick={() => setIsSidebarOpen(false)}
          />
        )}

        {/* Overlay для меню тестовых моделей */}
        {showPreviewModels && (
          <div
            className="fixed inset-0 z-20"
            onClick={() => setShowPreviewModels(false)}
          />
        )}
      </div>
    </>
  );
}
