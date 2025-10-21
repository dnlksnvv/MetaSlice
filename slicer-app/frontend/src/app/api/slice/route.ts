import { NextRequest, NextResponse } from 'next/server';

export async function POST(request: NextRequest) {
  console.log('🔵 [API] Получен запрос на слайсинг');
  
  try {
    // Получаем параметры из query string
    const searchParams = request.nextUrl.searchParams;
    const options = searchParams.get('options');

    if (!options) {
      console.error('❌ [API] Отсутствуют параметры слайсинга');
      return NextResponse.json(
        { error: 'Отсутствуют параметры слайсинга' },
        { status: 400 }
      );
    }

    console.log('⚙️ [API] Параметры:', JSON.parse(options));

    // Получаем тело запроса (STL файл в base64)
    const body = await request.text();

    if (!body) {
      console.error('❌ [API] Отсутствует STL файл');
      return NextResponse.json(
        { error: 'Отсутствует STL файл' },
        { status: 400 }
      );
    }

    console.log('📁 [API] Размер тела запроса:', body.length, 'байт');

    // URL бекенда (порт 8090 по умолчанию)
    const backendUrl = process.env.BACKEND_URL || 'http://localhost:8090';
    const targetUrl = `${backendUrl}/sliced?options=${encodeURIComponent(options)}`;
    
    console.log('📡 [API] Отправка на бекенд:', targetUrl);
    
    // Проксируем запрос к Go бекенду
    const backendResponse = await fetch(targetUrl, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/octet-stream',
      },
      body: body,
    });

    console.log('📥 [API] Ответ от бекенда, статус:', backendResponse.status);

    if (!backendResponse.ok) {
      const errorText = await backendResponse.text();
      console.error('❌ [API] Ошибка бекенда:', errorText);
      return NextResponse.json(
        { error: `Ошибка бекенда: ${errorText}` },
        { status: backendResponse.status }
      );
    }

    // Получаем G-code от бекенда
    const gcode = await backendResponse.text();
    console.log('✅ [API] G-code получен, размер:', gcode.length, 'символов');

    // Возвращаем G-code клиенту
    return new NextResponse(gcode, {
      status: 200,
      headers: {
        'Content-Type': 'text/plain',
      },
    });
  } catch (error) {
    console.error('❌ [API] Ошибка при слайсинге:', error);
    
    // Проверяем, не проблема ли с подключением к бекенду
    if (error instanceof TypeError && error.message.includes('fetch')) {
      return NextResponse.json(
        { error: 'Не удалось подключиться к бекенду. Убедитесь, что Go сервер запущен на порту 8080.' },
        { status: 503 }
      );
    }
    
    return NextResponse.json(
      { error: `Ошибка сервера: ${error instanceof Error ? error.message : 'Неизвестная ошибка'}` },
      { status: 500 }
    );
  }
}

