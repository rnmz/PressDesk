import { test, expect } from "@playwright/test";
import { randomUUID } from "node:crypto";
test.use({ channel: process.env.CHROME_CHANNEL || "chrome" });
test("setup, publication, role, employee, audit and restricted session", async ({
  page,
}) => {
  test.setTimeout(100000);
  const english = process.env.PRESSDESK_TEST_LOCALE !== "ru";
  const t = (ru: string, en: string) => (english ? en : ru);
  page.setDefaultTimeout(5000);
  const secret = process.env.PRESSDESK_SETUP_TOKEN!;
  const url = process.env.PRESSDESK_TEST_ORIGIN!;
  if (!secret || !url) throw Error("Fresh test installation required");
  const pass = randomUUID();
  const click = async (name: string) =>
    page.getByRole("button", { name, exact: true }).click();
  const field = (name: string) => page.getByLabel(name, { exact: true });
  const nav = (name: string) => page.getByRole("link", { name }).click();
  const review = async (name: string, target = page) => {
    const dir = process.env.PRESSDESK_UI_CAPTURE;
    if (!dir) return;
    const initial = target.viewportSize()!;
    for (const width of [1366, 390]) {
      await target.setViewportSize({ width, height: 820 });
      await target.evaluate(() => document.fonts.ready.then(() => undefined));
      await target.mouse.move(0,0);
      await target.screenshot({path: dir + "/" + name + width + ".png", animations:"disabled"});
      const extra = await target.evaluate(() => document.documentElement.scrollWidth - innerWidth);
      expect.soft(extra, name + " at " + width).toBeLessThanOrEqual(1);
    }
    await target.setViewportSize(initial);
  };
  const publicationName = t("Вестник города", "City Gazette");
  const save = async () => {
    await click(t("Сохранить", "Save"));
    await expect(page.getByRole("dialog")).toHaveCount(0);
  };
  await page.goto(url);
  if (english) {
    await expect(page.locator("html")).toHaveAttribute("lang", "en");
    await page.locator(".language-picker").selectOption("ru");
    await expect(page.locator("html")).toHaveAttribute("lang", "ru");
    await page.locator(".language-picker").selectOption("en");
    await expect(page.locator("html")).toHaveAttribute("lang", "en");
  } else {
    await page.locator(".language-picker").selectOption("ru");
    await expect(page.locator("html")).toHaveAttribute("lang", "ru");
  }
  await page
    .getByRole("link", { name: t("Как начать работу", "Getting started") })
    .click();
  await expect(
    page.getByRole("heading", {
      name: t("Руководство и справка", "Guide and help"),
    }),
  ).toBeVisible();
  await page
    .getByRole("searchbox", { name: t("Поиск по справке", "Search help") })
    .fill(t("тариф", "tariff"));
  await page
    .getByRole("button", { name: t("Блоки и тарифы", "Blocks and tariffs") })
    .click();
  await expect(
    page.getByRole("heading", {
      name: t("Блоки и тарифы", "Blocks and tariffs"),
    }),
  ).toBeVisible();
  await page
    .getByRole("link", { name: t("К входу", "Back to sign in") })
    .click();
  if (!english) {
    await page
      .getByRole("combobox", { name: "Язык интерфейса" })
      .selectOption("en");
    await expect(
      page.getByRole("heading", { name: "First administrator" }),
    ).toBeVisible();
    await page
      .getByRole("combobox", { name: "Interface language" })
      .selectOption("ru");
  }
  await expect(
    page.getByRole("heading", {
      name: t("Первый администратор", "First administrator"),
    }),
  ).toBeVisible();
  await page
    .getByText(t("Где взять код установки?", "Where do I find the setup code?"))
    .click();
  await expect(page.locator(".login-guidance p")).toContainText(
    "Start-PressDesk.cmd",
  );
  await click(t("Показать пароль", "Show password"));
  await expect(field(t("Пароль", "Password"))).toHaveAttribute("type", "text");
  await click(t("Скрыть пароль", "Hide password"));
  await field(t("Код установки", "Setup code")).fill(secret);
  await field(t("Имя и фамилия", "Full name")).fill("Анна Орлова");
  await field(t("Электронная почта", "Email")).fill("editor@example.org");
  await field(t("Пароль", "Password")).fill(pass);
  await click(t("Создать администратора", "Create administrator"));
  await expect(
    page.getByRole("heading", {
      name: t("Издания", "Publications"),
      exact: true,
    }),
  ).toBeVisible();
  await page
    .locator("header")
    .getByRole("link", { name: t("Справка", "Help") })
    .click();
  await expect(
    page.getByRole("heading", {
      name: t("Издания", "Publications"),
      exact: true,
    }),
  ).toBeVisible();
  if (process.env.PRESSDESK_HELP_CAPTURE)
    await page.screenshot({ path: "../.local-data/help-review.png" });
  await page
    .getByRole("link", { name: t("Открыть раздел", "Open section") })
    .click();
  await click(t("Сменить пароль", "Change password"));
  await field(t("Текущий пароль", "Current password")).fill(pass);
  await field(t("Новый пароль", "New password")).fill(randomUUID());
  await field(t("Повторите пароль", "Repeat password")).fill(randomUUID());
  await click(t("Сохранить", "Save"));
  await expect(page.getByRole("alert")).toContainText(
    t("Пароли не совпадают.", "Passwords do not match."),
  );
  await page.keyboard.press("Escape");
  await click(t("Добавить издание", "Add publication"));
  await field(t("Название", "Name")).fill(publicationName);
  await save();
  await page.getByText(publicationName).click();
  await field(t("Число полос", "Number of pages")).fill("16");
  await save();
  await page.reload();
  await expect(page.getByText(t("16 стр.", "16 pp."))).toBeVisible();
  await field(t("Поиск", "Search")).fill("Missing");
  await field(t("Поиск", "Search")).press("Enter");
  await click(t("Сбросить фильтры", "Clear filters"));
  await expect(page.getByText(publicationName)).toBeVisible();
  await field(t("Статус", "Status")).selectOption("inactive");
  await expect(page.getByText(publicationName)).toHaveCount(0);
  await field(t("Статус", "Status")).selectOption("active");
  await expect(page.getByText(publicationName)).toBeVisible();
  await click(t("Обновить", "Refresh"));
  await nav(t("Дизайн и шаблоны","Design and templates"));
  const designForm=page.locator("#design-form");
  await designForm.locator("input").first().waitFor();
  await review("templates");
  await field(t("Верхний колонтитул","Header")).fill("Вестник · {issue} · {date}");
  if(process.env.PRESSDESK_TEST_FONT){
   await designForm.locator('input[accept*="ttf"]').setInputFiles(process.env.PRESSDESK_TEST_FONT)
   await expect(page.getByText(/Go-Regular.ttf/)).toBeVisible()
  }
  if(process.env.PRESSDESK_TEST_BG){
   await click(t("Последняя","Back"))
   await designForm.locator('input[accept*=".pdf"]').setInputFiles(process.env.PRESSDESK_TEST_BG)
   await expect(page.locator(".design-preview img.under")).toBeVisible({timeout:20000})
   await click(t("Обложка","Cover"))
  }
  await page.evaluate(()=>window.scrollTo(0,0))
  const previewSize=await page.locator(".design-preview .design-trim").boundingBox()
  expect(previewSize!.width).toBeGreaterThan(200)
  expect(previewSize!.height/previewSize!.width).toBeCloseTo(420/297,2)
  await page.screenshot({path:"test-results/design.png"})
  await designForm.locator("button.primary").click()
  await expect(page.getByRole("status").filter({hasText:t("Дизайн сохранён","Design saved")})).toBeVisible({timeout:15000})
  await nav(t("Выпуски", "Issues"));
  await click(t("Настроить расписание", "Configure schedule"));
  await page
    .getByRole("combobox", { name: t("Периодичность", "Frequency") })
    .selectOption("daily");
  await field(t("Начало", "Start")).fill("2091-02-01");
  await field(t("Окончание", "End")).fill("2091-02-03");
  await field(t("Вёрстка", "Layout")).check();
  await field(t("Пропустить даты", "Skip dates")).fill("2091-02-02");
  await page
    .getByRole("button", { name: t("Добавить", "Add"), exact: true })
    .first()
    .click();
  await save();
  await click(t("Создать по расписанию", "Create from schedule"));
  await field(t("По дату", "Through date")).fill("2091-02-03");
  await click(t("Показать даты", "Show dates"));
  await expect(
    page.getByText(t("Новых выпусков — 2", "New issues — 2")),
  ).toBeVisible();
  await click(t("Создать выпуски", "Create issues"));
  await expect(
    page.getByRole("button", { name: t("01.02.2091 №1", "01/02/2091 №1") }),
  ).toBeVisible();
  if (process.env.PRESSDESK_CAPTURE)
    await page.screenshot({ path: "../.local-data/planning.png" });
  await field(t("Статус выпуска", "Issue status")).selectOption("published");
  await expect(page.locator(".entry")).toHaveCount(0);
  await field(t("Статус выпуска", "Issue status")).selectOption("");
  await expect(page.locator(".entry")).toHaveCount(2);
  await click(t("Обновить выпуски", "Refresh issues"));
  await click(t("Дедлайны", "Deadlines"));
  await click(t("Предыдущий месяц", "Previous month"));
  await expect(
    page.getByText(t("31.01.2091 · 17:00", "31/01/2091 · 17:00")),
  ).toBeVisible();
  await click(t("Следующий месяц", "Next month"));
  await click(t("Календарь", "Calendar"));
  await click(t("01.02.2091 №1", "01/02/2091 №1"));
  await click(t("Открыть приём рекламы", "Open advertising intake"));
  await click(t("Подтвердить", "Confirm"));
  await expect(
    page.getByText(t("Приём рекламы", "Ad intake"), { exact: true }).last(),
  ).toBeVisible();
  await click(t("01.02.2091 №1", "01/02/2091 №1"));
  await expect(
    page.getByRole("button", {
      name: t("Открыть вёрстку и PDF", "Open layout and PDF"),
    }),
  ).toBeVisible();
  const publications = await (
    await page.request.get(`${url}/api/v1/publications`)
  ).json();
  const issueList = await (
    await page.request.get(
      `${url}/api/v1/issues?publicationId=${publications.items[0].id}&from=2091-02-01&to=2091-02-03`,
    )
  ).json();
  const layoutPage = await page.context().newPage();
  layoutPage.setDefaultTimeout(5000);
  await layoutPage.goto(`${url}/#/layout?issue=${issueList.items[0].id}`);
  const tool = (name: string) =>
    layoutPage.getByRole("button", { name, exact: true });
  await expect
    .soft(layoutPage.locator(".layout-toolbar label"))
    .toContainText(t("Полоса", "Page"), { timeout: 800 });
  await expect(layoutPage.locator(".running:not(.foot)")).toContainText("Вестник · №1 · 01.02.2091")
  await expect(layoutPage.locator(".grid-guide i")).toHaveCount(3)
  await tool(t("Добавить рамку", "Add rectangle")).click();
  await review("layout", layoutPage);
  await tool(t("Удалить объект", "Delete object")).click();
  await tool(t("Добавить линию", "Add line")).click();
  await tool(t("Отменить действие", "Undo")).click();
  await tool(t("Повторить действие", "Redo")).click();
  await expect(layoutPage.locator(".canvas-element.line")).toHaveCount(1);
  await expect
    .soft(layoutPage.locator(".canvas-element.line"))
    .toHaveCSS("padding-top", "0px", { timeout: 300 });
  await layoutPage.locator(".layers button").click();
  await tool(t("Удалить объект", "Delete object")).click();
  await tool(t("Следующая полоса", "Next page")).click();
  await expect(layoutPage.locator(".layout-toolbar select")).toHaveValue("1");
  await tool(t("Предыдущая полоса", "Previous page")).click();
  await layoutPage.locator(".layout-toolbar select").selectOption("1");
  if(process.env.PRESSDESK_TEST_BG){
    await layoutPage.locator(".layout-toolbar select").selectOption("15")
    await layoutPage.getByRole("checkbox",{name:t("Готовая полоса","Finished page")}).check()
    await expect(layoutPage.locator(".running")).toHaveCount(0)
    await expect(layoutPage.locator(".under")).toBeVisible()
  }
  await layoutPage.locator(".layout-toolbar select").selectOption("0");
  await layoutPage
    .getByRole("button", { name: t("Добавить текст", "Add text") })
    .click();
  await layoutPage
    .getByLabel(t("Текст", "Text"), { exact: true })
    .fill("Первая полоса");
  await layoutPage
    .getByRole("button", { name: t("Сохранить версию", "Save version") })
    .click();
  await expect(
    layoutPage.getByText(
      t("Версия макета сохранена.", "Layout version saved."),
    ),
  ).toBeVisible();
  const proof=layoutPage.waitForEvent("download");
  await tool(t("Пробный PDF полосы · 1","Page proof PDF · 1")).click();
  expect((await proof).suggestedFilename()).toContain("-v1-p1.pdf");
  const designUrl=url+"/api/v1/publications/"+publications.items[0].id+"/design"
  const firstVersion=await (await page.request.get(designUrl)).json()
  firstVersion.masters[0].header="Новое оформление"
  expect((await page.request.put(designUrl,{headers:{"X-PressDesk":"1"},data:firstVersion})).status()).toBe(200)
  await layoutPage.reload();
  await expect(layoutPage.locator(".running:not(.foot)")).toContainText("Вестник · №1")
  await expect(layoutPage.locator(".print-tools select").first()).toHaveValue("1")
  await expect(layoutPage.locator(".canvas-element")).toContainText(
    "Первая полоса",
  );
  const undo = layoutPage.getByRole("button", {
    name: t("Отменить действие", "Undo"),
  });
  const saveLayout = layoutPage.getByRole("button", {
    name: t("Сохранить версию", "Save version"),
  });
  await layoutPage.locator(".canvas-element").click();
  await layoutPage.getByLabel(t("Текст", "Text"), { exact: true }).focus();
  await layoutPage.keyboard.press("Tab");
  await expect(undo).toBeDisabled();
  await expect(saveLayout).toBeDisabled();
  await layoutPage
    .getByLabel(t("Текст", "Text"), { exact: true })
    .fill("Правка");
  await undo.click();
  await expect(saveLayout).toBeDisabled();
  await expect(layoutPage.locator(".canvas-element")).toContainText(
    "Первая полоса",
  );
  for (const [width, height] of [
    [1920, 1080],
    [1536, 864],
    [1366, 768],
    [1280, 720],
    [1024, 768],
    [768, 1024],
    [390, 844],
  ]) {
    await layoutPage.setViewportSize({ width, height });
    for (const panel of await layoutPage.locator(".layout-tools").all()) {
      await expect(panel).toBeVisible();
      await expect(panel).not.toHaveCSS("color", "rgb(255, 255, 255)");
    }
    await layoutPage.screenshot({
      path: "test-results/editor-" + width + ".png",
      fullPage: true,
    });
  }
  await layoutPage.setViewportSize({ width: 1366, height: 768 });
  for (const zoom of [1, 1.25, 1.5]) {
    await layoutPage
      .locator("body")
      .evaluate((body, scale) => (body.style.zoom = String(scale)), zoom);
    await expect(layoutPage.locator(".layout-tools")).toHaveCount(2);
    await layoutPage.screenshot({
      path: "test-results/zoom-" + zoom + ".png",
      fullPage: true,
    });
  }
  await layoutPage.locator("body").evaluate((body) => (body.style.zoom = "1"));
  await tool(t("Добавить линию", "Add line")).click();
  layoutPage.once("dialog", (dialog) => dialog.dismiss());
  await layoutPage
    .getByRole("link", { name: t("К выпускам", "Back to issues") })
    .click();
  await expect
    .soft(layoutPage.locator(".canvas-element.line"))
    .toHaveCount(1, { timeout: 800 });
  if (await layoutPage.locator(".canvas-element.line").count())
    await undo.click();
  await layoutPage.close();
  await page.keyboard.press("Escape");
  await click(t("Создать 02.02.2091", "Create 02/02/2091"));
  await save();
  await click(t("02.02.2091 №3", "02/02/2091 №3"));
  await click(t("Изменить", "Edit"));
  await field(t("Количество полос", "Page count")).fill("24");
  await save();
  await click(t("02.02.2091 №3", "02/02/2091 №3"));
  await click(t("Отменить выпуск", "Cancel issue"));
  await field(t("Причина отмены", "Cancellation reason")).fill(
    "Праздничный день",
  );
  await click(t("Подтвердить", "Confirm"));
  await click(t("Список", "List"));
  await expect(
    page.getByText(t("24 полос · Вручную", "24 pages · Manual")),
  ).toBeVisible();
  await page.getByText(t("24 полос · Вручную", "24 pages · Manual")).click();
  await expect(page.getByText("Праздничный день")).toBeVisible();
  await page.keyboard.press("Escape");
  await nav(t("Клиенты", "Customers"));
  await click(t("Добавить клиента", "Add customer"));
  await page
    .getByRole("combobox", { name: t("Тип", "Type"), exact: true })
    .selectOption("organization");
  await field(t("Название клиента", "Customer name")).fill("Книжный дом");
  await field(t("Юридическое название", "Legal name")).fill(
    "ООО Северные книги",
  );
  await field(t("Телефон", "Phone")).fill("+7 900 000 00 01");
  await field(t("Теги через запятую", "Tags separated by commas")).fill(
    "Книги, Партнёр",
  );
  await save();
  await expect(page.getByText("Книжный дом", { exact: true })).toBeVisible();
  await click(t("Добавить клиента", "Add customer"));
  await field(t("ФИО", "Full name")).fill("Пётр Книжный");
  await field(t("Телефон", "Phone")).fill("8(900)000-00-01");
  await click(t("Сохранить", "Save"));
  await expect(
    page.getByText(t("Возможные дубли", "Possible duplicates")),
  ).toBeVisible();
  await click(t("Сохранить отдельно", "Save separately"));
  await page.getByText("Пётр Книжный", { exact: true }).click();
  await page
    .getByRole("combobox", { name: t("Статус", "Status"), exact: true })
    .selectOption({ label: t("В архиве", "Archived") });
  await save();
  await expect(
    page.getByText(t("В архиве", "Archived"), { exact: true }),
  ).toBeVisible();
  await field(t("Статус клиента", "Customer status")).selectOption("inactive");
  await expect(page.getByText("Пётр Книжный", { exact: true })).toBeVisible();
  await field(t("Статус клиента", "Customer status")).selectOption("active");
  await field(t("Тип клиента", "Customer type")).selectOption("organization");
  await field(t("Поиск клиентов", "Search customers")).fill("Книжный");
  await click(t("Найти", "Find"));
  await expect(page.getByText("Книжный дом", { exact: true })).toBeVisible();
  await nav(t("Блоки и тарифы", "Blocks and tariffs"));
  await click(t("Добавить блок", "Add block"));
  await field(t("Название блока", "Block name")).fill("Четверть полосы");
  await field(t("Код блока", "Block code")).fill("A-01");
  await field(t("Ширина, мм", "Width, mm")).fill("138");
  await field(t("Высота, мм", "Height, mm")).fill("200");
  await field(t("Цена, RUB", "Price, RUB")).fill("4500,25");
  await save();
  await page.getByText("Четверть полосы", { exact: true }).click();
  await click(t("Назначить тариф", "Set tariff"));
  await field(t("Цена, RUB", "Price, RUB")).fill("5250,50");
  await field(t("Действует с", "Effective from")).fill("2091-02-01");
  await field(t("Основание", "Reason")).fill("Пересмотр цен с февраля");
  await save();
  await field(t("Цена на дату", "Price on date")).fill("2091-02-01");
  await expect(page.locator(".block-bottom strong")).toHaveText(
    t("5 250,50 RUB", "5,250.50 RUB"),
  );
  await page.reload();
  await expect(page.locator(".block-bottom strong")).toHaveText(
    t("4 500,25 RUB", "4,500.25 RUB"),
  );
  await page.getByText("Четверть полосы", { exact: true }).click();
  await expect(page.getByText("Пересмотр цен с февраля")).toBeVisible();
  await expect(page.locator(".revision")).toHaveCount(2);
  if (process.env.PRESSDESK_CAPTURE)
    await page.screenshot({ path: "../.local-data/catalog.png" });
  await page.keyboard.press("Escape");
  await field(t("Доступность", "Availability")).selectOption("active");
  await field(t("Поиск блоков", "Search blocks")).fill("A-01");
  await click(t("Найти", "Find"));
  await expect(page.locator(".block-bottom strong")).toBeVisible();
  await nav(t("Заказы", "Orders"));
  await click(t("Новый заказ", "New order"));
  await review("order");
  await page
    .getByPlaceholder(t("Название, телефон или почта", "Name, phone or email"))
    .fill("Книжный дом");
  await page.getByRole("button", { name: "Книжный дом", exact: true }).click();
  if (process.env.PRESSDESK_HELP_CAPTURE)
    await page.screenshot({ path: "../.local-data/order-picker-review.png" });
  await field(t("Месяц выпусков", "Issue month")).fill("2091-02");
  await field(t("Рекламный блок", "Advertising block")).selectOption({
    label: t(
      "A-01 · Четверть полосы · 138×200 мм",
      "A-01 · Четверть полосы · 138×200 mm",
    ),
  });
  await page
    .getByRole("checkbox", { name: t("01.02.2091", "01/02/2091") })
    .check();
  await expect(
    page.getByRole("checkbox", { name: t("03.02.2091", "03/02/2091") }),
  ).toHaveCount(0);
  await click(t("Следующий месяц", "Next month"));
  await expect(
    page.getByText(t("Выбранные выпуски · 1", "Selected issues · 1")),
  ).toBeVisible();
  await click(t("Предыдущий месяц", "Previous month"));
  await expect(
    page.getByRole("checkbox", { name: t("01.02.2091", "01/02/2091") }),
  ).toBeChecked();
  await field(t("Заголовок", "Headline")).fill("Книги месяца");
  page.once("dialog",async d=>{expect(d.type()).toBe("confirm");await d.dismiss()});
  await page.keyboard.press("Escape");
  await expect(field(t("Заголовок","Headline"))).toHaveValue("Книги месяца");
  await field(
    t("Прикрепить JPG, PNG, WebP или PDF", "Attach JPG, PNG, WebP or PDF"),
  ).setInputFiles({
    name: "макет.pdf",
    mimeType: "application/pdf",
    buffer: Buffer.from("%PDF-1.4\nexample\n%%EOF"),
  });
  await click(
    t("Добавить объявление · 1 выпуск", "Add advertisement · 1 issue"),
  );
  await click(t("Изменить размещения", "Edit placements"));
  await click(
    t("Применить размещения · 1 выпуск", "Apply placements · 1 issue"),
  );
  await click(t("Добавить ещё объявление", "Add another advertisement"));
  await field(t("Месяц выпусков", "Issue month")).fill("2091-02");
  await field(t("Рекламный блок", "Advertising block")).selectOption({
    index: 1,
  });
  await page
    .getByRole("checkbox", { name: t("01.02.2091", "01/02/2091") })
    .check();
  await field(t("Заголовок", "Headline")).fill("Second");
  await page
    .getByRole("combobox", { name: t("Тип объявления", "Advertisement type") })
    .selectOption("free");
  const add = page.getByRole("button", {
    name: t("Добавить объявление · 1 выпуск", "Add advertisement · 1 issue"),
  });
  await expect(add).toBeDisabled();
  await field(
    t("Основание бесплатного размещения", "Reason for free placement"),
  ).fill("Public service");
  await add.click();
  const second = page.locator(".ad-builder").filter({ hasText: "Second" });
  await second
    .getByRole("button", {
      name: t("Изменить объявление", "Edit advertisement"),
    })
    .click();
  await second
    .getByRole("button", { name: t("Убрать", "Remove"), exact: true })
    .click();
  await expect(
    page.getByRole("button", { name: t("Создать заказ", "Create order") }),
  ).toBeEnabled({ timeout: 1000 });
  let failedUpload = false;
  await page.route("**/attachments?filename=*", async (route) => {
    if (!failedUpload) {
      failedUpload = true;
      await route.fulfill({
        status: 503,
        json: { error: { code: "UNAVAILABLE" } },
      });
    } else {
      await route.continue();
    }
  });
  await page.route(
    "**/api/v1/orders",
    async (route) => {
      const committed = await route.fetch();
      expect(committed.status()).toBe(200);
      await route.abort("failed");
    },
    { times: 1 },
  );
  await click(t("Создать заказ", "Create order"));
  await expect(
    page.getByText(t("Сервер не отвечает", "Server unavailable")),
  ).toBeVisible();
  await click(t("Создать заказ", "Create order"));
  await expect(
    page.getByText(t("Черновик сохранён", "The draft is saved")),
  ).toBeVisible();
  await click(t("Повторить загрузку", "Retry upload"));
  await page.unroute("**/attachments?filename=*");
  await expect(page.getByRole("dialog")).toHaveCount(0);
  await page.getByRole("button", { name: /Книжный дом/ }).click();
  await expect(page.getByRole("dialog")).toBeVisible();
  await expect(
    page
      .getByRole("dialog")
      .getByRole("button", { name: t("Платежи", "Payments") }),
  ).toHaveCount(0);
  if (process.env.PRESSDESK_HELP_CAPTURE)
    await page.screenshot({ path: "../.local-data/order-review.png" });
  await page.keyboard.press("Escape");
  await expect(page.getByRole("dialog")).toHaveCount(0);
  await page.getByRole("button", { name: /Книжный дом/ }).click();
  await field(
    t("Прикрепить JPG, PNG, WebP или PDF", "Attach JPG, PNG, WebP or PDF"),
  ).setInputFiles({
    name: "дополнение.pdf",
    mimeType: "application/pdf",
    buffer: Buffer.from("%PDF-1.4\nexample\n%%EOF"),
  });
  await expect(page.getByRole("link", { name: /макет\.pdf/ })).toBeVisible();
  await expect(
    page.getByRole("link", { name: /дополнение\.pdf/ }),
  ).toBeVisible();
  await click(t("Редактировать черновик", "Edit draft"));
  await click(t("Изменить объявление", "Edit advertisement"));
  await field(t("Заголовок", "Headline")).fill("Книги недели");
  await click(t("Готово", "Done"));
  await click(t("Сохранить черновик", "Save draft"));
  await expect(page.getByRole("dialog")).toHaveCount(0);
  await page.getByRole("button", { name: /Книжный дом/ }).click();
  await expect(
    page.getByRole("heading", { name: /Книги недели/ }),
  ).toBeVisible();
  await expect(page.getByRole("link", { name: /макет\.pdf/ })).toBeVisible();
  await click(t("Отправить на подтверждение", "Submit for confirmation"));
  await click(t("Подтвердить действие", "Confirm action"));
  await click(t("Отменить размещение", "Cancel placement"));
  await expect(
    page.getByText(
      t("Будет отменено только это размещение", "Only this placement"),
    ),
  ).toBeVisible();
  await expect(field(t("Причина отмены", "Cancellation reason"))).toBeVisible();
  await page
    .getByRole("dialog")
    .last()
    .getByRole("button", { name: t("Отмена", "Cancel") })
    .click();
  await click(t("Открыть платежи заказа", "Open order payments"));
  await click(t("Новый тестовый платёж", "New simulated payment"));
  await expect(
    page.getByRole("dialog").getByText(/Z-\d+ · Книжный дом/),
  ).toBeVisible();
  if (process.env.PRESSDESK_HELP_CAPTURE)
    await page.screenshot({ path: "../.local-data/payment-picker-review.png" });
  await page.getByRole("combobox",{name:t("Способ оплаты","Payment method")}).selectOption("card")
  await field(t("Сумма", "Amount")).fill("999999.00");
  await expect(page.getByRole("alert")).toContainText(
    t("Сумма превышает остаток", "The amount exceeds the outstanding balance"),
  );
  await expect(
    page.getByRole("button", { name: t("Записать платёж", "Record payment") }),
  ).toBeDisabled();
  await field(t("Сумма", "Amount")).fill("100.00");
  await click(t("Записать платёж", "Record payment"));
  await expect(page.getByRole("dialog")).toHaveCount(0);
  await expect(
    page.getByText(t("Получено · 100,00 RUB", "Received · 100.00 RUB")).first(),
  ).toBeVisible();
  await click(t("Действия с платежом", "Payment actions"));
  await expect(page.getByRole("dialog")).toContainText(
    t("Весь заказ", "Whole order"),
  );
  await click(t("Уточнить назначение","Choose specific target"));
  await field(t("Сумма","Amount")).fill("1");
  await expect(page.getByRole("button",{name:t("Распределить сумму","Allocate amount")})).toBeDisabled();
  await expect(page.locator(".picker-results button").first()).toBeVisible();
  await click(t("Весь заказ","Whole order"));
  await field(t("Сумма", "Amount")).fill("1000");
  await expect(page.getByRole("alert")).toContainText(
    t(
      "Сумма превышает доступный остаток",
      "The amount exceeds the available balance",
    ),
  );
  await expect(
    page.getByRole("button", {
      name: t("Распределить сумму", "Allocate amount"),
    }),
  ).toBeDisabled();
  await field(t("Сумма", "Amount")).fill("100.00");
  await click(t("Распределить сумму", "Allocate amount"));
  await expect(page.getByRole("dialog")).toHaveCount(0)
  const paymentAction=()=>page.getByRole("combobox",{name:t("Операция","Action"),exact:true})
  const paymentButton=t("Действия с платежом","Payment actions")
  await page.locator("section.payment-balances summary").click()
  await click(paymentButton)
  await expect(paymentAction()).toHaveValue("release")
  await page.getByRole("combobox",{name:t("Распределение","Allocation"),exact:true}).selectOption({index:1})
  await field(t("Сумма","Amount")).fill("10.00")
  await field(t("Основание","Reason")).fill("Release")
  await click(t("Освободить распределение","Release allocation"))
  await expect(page.getByRole("dialog")).toHaveCount(0)
  await click(paymentButton)
  await paymentAction().selectOption("refund")
  await expect(field(t("Сумма","Amount"))).toHaveValue(/10[.,]00/)
  await field(t("Основание","Reason")).fill("Test refund")
  await click(t("Записать возврат","Record refund"))
  await expect(page.getByRole("dialog")).toHaveCount(0)
  await click(t("Новый тестовый платёж","New simulated payment"))
  await page.getByRole("combobox",{name:t("Способ оплаты","Payment method")}).selectOption("bank")
  await field(t("Сумма","Amount")).fill("5.00")
  await click(t("Записать платёж","Record payment"))
  const extra=page.locator("section.payment-balances").filter({hasText:t("Получено · 5,00 RUB","Received · 5.00 RUB")})
  await extra.getByRole("button",{name:paymentButton}).click()
  await paymentAction().selectOption("reverse")
  await field(t("Основание","Reason")).fill("Test reversal")
  await click(t("Сторнировать платёж","Reverse payment"))
  await expect(page.getByRole("dialog")).toHaveCount(0);
  await nav(t("Заказы", "Orders"));
  await page.getByRole("button", { name: /Книжный дом/ }).click();
  await expect(
    page.getByRole("button", {
      name: t("Отменить размещение", "Cancel placement"),
    }),
  ).toBeDisabled();
  await expect(
    page.getByText(
      t(
        "Отмена заказа и его размещений недоступна",
        "The order and its placements cannot be cancelled",
      ),
    ),
  ).toBeVisible();
  await expect(
    page.getByRole("button", {
      name: t("Материалы готовы", "Mark materials ready"),
    }),
  ).toHaveCount(0);
  await click(t("Подтвердить заказ", "Confirm order"));
  await click(t("Подтвердить действие", "Confirm action"));
  await click(t("Материалы готовы", "Mark materials ready"));
  await expect(
    page.getByText(
      t(
        "Запишите этот статус, когда материалы объявления готовы к вёрстке.",
        "Use this status when the advertisement materials are ready for layout.",
      ),
    ),
  ).toBeVisible();
  await click(t("Подтвердить действие", "Confirm action"));
  await expect(
    page
      .locator(".appearance-info")
      .filter({ hasText: t("Подготовлено", "Prepared") }),
  ).toBeVisible();
  await page.keyboard.press("Escape");
  await nav(t("Вёрстка и PDF", "Layout and PDF"));
  await field(t("Месяц","Month")).fill("2091-02");
  const layouts=page.locator(".monthly tbody a");
  await expect(layouts.nth(1)).toBeVisible();
  await review("monthly");
  await layouts.first().click();
  await nav(t("Все выпуски","All issues"));
  await expect(layouts.nth(1)).toBeVisible();
  await nav(t("Отчёты","Reports"));
  await field(t("Месяц","Month")).fill("2091-02");
  await expect(page.getByRole("heading",{name:t("По сотрудникам","By salesperson")})).toBeVisible();
  await review("report");
  await page.locator(".monthly .stats button.late").click();
  await expect(page.locator(".monthly tbody")).toHaveCount(0);
  await page.locator(".monthly .stats button.total").click();
  await page.locator(".monthly select").last().selectOption({index:1});
  await expect(page.locator(".monthly table").first().locator("tbody tr")).toHaveCount(1);
  await click(t("Обновить","Refresh"));
  await expect(page.locator(".monthly table").first().locator("tbody tr")).toHaveCount(1);
  const xlsx=page.waitForEvent("download");
  await click(t("Скачать Excel","Download Excel"));
  const fileXlsx=await xlsx;
  expect(fileXlsx.suggestedFilename()).toContain("2091-02.xlsx");
  const reportBook=new (await import("exceljs")).default.Workbook();
  await reportBook.xlsx.readFile(await fileXlsx.path());
  const issueSheet=reportBook.getWorksheet(t("Выпуски","Issues"))!;
  expect(issueSheet.rowCount).toBe(3);
  expect(issueSheet.getCell("A2").value).toBe(t("Выпуск","Issue"));
  expect(issueSheet.getCell("B3").value).toEqual(new Date("2091-02-01"));
  expect(reportBook.getWorksheet(t("Экономика выпусков","Issue profitability"))).toBeDefined();
  const csv=page.waitForEvent("download");
  await click(t("Скачать CSV","Download CSV"));
  const downloaded=await csv;
  expect(downloaded.suggestedFilename()).toContain("2091-02.csv");
  const content=await (await import("node:fs/promises")).readFile(await downloaded.path(),"utf8");
  expect(content).toContain(t("01.02.2091","01/02/2091"));
  expect(content).toContain(t("Экономика выпусков","Issue profitability"))
  expect(content).not.toContain(t("03.02.2091","03/02/2091"));
  await nav(t("Платежи", "Payments"));
  if (!english) {
    await page
      .getByRole("combobox", { name: "Язык интерфейса" })
      .selectOption("en");
    await expect(page.getByRole("heading", { name: "Payments" })).toBeVisible();
    await expect(
      page.getByText("Simulation. No money is charged."),
    ).toBeVisible();
    await page.reload();
    await expect(page.getByRole("link", { name: "Orders" })).toBeVisible();
    await page
      .getByRole("combobox", { name: "Interface language" })
      .selectOption("ru");
  }
  await expect(
    page.getByRole("heading", { name: t("Платежи", "Payments") }),
  ).toBeVisible();
  if (process.env.PRESSDESK_CHROMIUM_PATH) {
    const api = url + "/api/v1/";
    const request = page.request;
    const write = async (path: string, data: object, method = "POST") =>
      request.fetch(api + path, {
        method,
        headers: { "X-PressDesk": "1" },
        data,
      });
    const post = async (path: string, data: object) => {
      const response = await write(path, data);
      expect(
        response.status(),
        path + " " + (await response.text()).slice(0, 120),
      ).toBe(200);
      return response.json();
    };
    const orders = (await (await request.get(api + "orders")).json()).items;
    expect(orders).toHaveLength(1);
    const order = orders[0];
    const issue = "issues/" + issueList.items[0].id;
    const status = (path: string, version: number, status: string) =>
      post(path + "/status", { version, status });
    const receipt = {
      requestId: randomUUID(),
      orderId: order.id,
      currency: "RUB",
      amount: "5160.50",
      method: "cash",
    };
    const [first, retry] = await Promise.all([
      post("payments", receipt),
      post("payments", receipt),
    ]);
    expect(first.id).toBe(retry.id);
    expect(
      (
        await write("payments", {
          ...receipt,
          requestId: randomUUID(),
          amount: "0.01",
        })
      ).status(),
    ).toBe(409);
    const source = order.ads[0];
    const free = await post("orders", {
      version: 0,
      customerId: order.customerId,
      notes: "",
      ads: [
        {
          kind: "free",
          headline: t("Городская библиотека","City Library"),
          body: "Вход свободный",
          contacts: "",
          notes: "",
          category: "Город",
          freeReason: "Социальная реклама",
          publicationId: source.publicationId,
          blockId: source.blockId,
          issues: [issueList.items[0].id],
        },
      ],
    });
    const placement = (o: typeof order) =>
      "orders/" + o.id + "/appearances/" + o.ads[0].issues[0].appearanceId;
    await status("orders/" + free.id, 1, "awaiting_confirmation");
    await status("orders/" + free.id, 2, "confirmed");
    const scope="?pub="+source.publicationId+"&month=2091-02"
    await page.goto(url+"/#/dashboard"+scope)
    await expect(page.locator(".summary")).toBeVisible()
    await review("dashboard")
    await expect(page.locator(".entry").first()).toContainText(/5.250[.,]50/)
    await page.locator(".entry button").first().click()
    await page.locator("dialog input").fill("100.25")
    await click(t("Сохранить","Save"))
    await expect(page.locator(".entry").first()).toContainText(/100[.,]25/)
    expect((await write(issue+"/cost",{version:0,currency:"RUB",scale:2,amount:"1"},"PUT")).status()).toBe(409)
    await expect(page.locator(".entry").first()).toContainText(/5.150[.,]25/)
    await page.goto(url+"/#/notifications"+scope)
    await review("notifications")
    await click(t("Отметить прочитанным","Mark as read"))
    await expect(page.getByText(t("За выбранный месяц нет новых уведомлений","No new notifications for this month"))).toBeVisible()
    await page.getByLabel(t("Показать прочитанные","Show read notifications")).check()
    await expect(page.locator(".item").first()).toBeVisible()
    await page.goto(url+"/#/layout?issue="+issueList.items[0].id+"&appearance="+free.ads[0].issues[0].appearanceId)
    await expect(page.locator(".booking select")).toHaveValue(free.ads[0].issues[0].appearanceId)
    await page.locator(".booking select").selectOption(free.ads[0].issues[0].appearanceId)
    await review("booking")
    await page.locator(".booking .map button").nth(4).click()
    await expect(page.locator(".canvas-element.ad")).toHaveCount(1)
    await page.locator(".booking select").selectOption(free.ads[0].issues[0].appearanceId)
    await expect(page.locator(".booking .map button").nth(4)).toBeDisabled()
    await page.locator(".booking .map button").nth(5).click()
    await expect(page.locator(".canvas-element.ad")).toHaveCount(1)
    await click(t("Отменить действие","Undo"))
    await expect(page.getByText(t("Личный черновик сохранён","Private draft saved"))).toBeVisible()
    const draft=await (await request.get(api+issue+"/layout/draft")).json()
    expect(draft.document.pages[5].elements).toHaveLength(0)
    expect(draft.document.pages[4].elements[0].appearanceId).toBe(free.ads[0].issues[0].appearanceId)
    expect((await write(issue+"/layout/draft",{...draft,revision:draft.revision-1},"PUT")).status()).toBe(409)
    expect((await write(issue+"/layout",{document:draft.document,version:draft.base,draftRevision:draft.revision-1},"PUT")).status()).toBe(409)
    page.once("dialog", dialog=>dialog.accept())
    await page.reload()
    page.once("dialog", dialog=>dialog.accept())
    await click(t("Восстановить черновик","Recover draft"))
    await click(t("Сохранить версию","Save version"))
    await expect(page.getByText(t("Версия макета сохранена.","Layout version saved."))).toBeVisible()
    const reserved=await (await request.get(api+issue+"/layout")).json()
    expect(reserved.problems).toContain("MATERIAL_PENDING")
    expect((await (await request.get(api+issue+"/layout/draft")).json()).document).toBeFalsy()
    await page.locator(".workbar summary").first().click()
    await expect(page.locator(".version-row")).toHaveCount(2)
    page.once("dialog", dialog=>dialog.accept())
    await page.locator(".version-row button").last().click()
    await expect(page.getByRole("button",{name:t("Сохранить версию","Save version")})).toBeEnabled()
    await click(t("Отменить действие","Undo"))
    await status(placement(free), 1, "prepared");
    const issueCard=url+"/#/issues?issue="+issueList.items[0].id
    const transitionIssue=async (action:string)=>{
     await page.goto(issueCard)
     if(!await page.locator("dialog").count() && page.url()===issueCard)await page.reload()
     await click(action)
     await click(t("Подтвердить","Confirm"))
     await expect(page.getByRole("dialog")).toHaveCount(0)
    }
    const transitionOrder=async (number:string,action:string)=>{
     await nav(t("Заказы","Orders"))
     await page.locator("button.line").filter({hasText:number}).click()
     await click(action)
     const update=page.waitForResponse(r=>r.request().method()==="POST" && r.url().endsWith("/status"))
     await click(t("Подтвердить действие","Confirm action"))
     expect((await update).status()).toBe(200)
     await expect(page.getByRole("dialog")).toHaveCount(1)
     await expect(page.getByRole("button",{name:action,exact:true})).toHaveCount(0)
     await page.keyboard.press("Escape")
    }
    await transitionIssue(t("Начать вёрстку","Start layout"))
    await page.goto(url+"/#/layout?issue="+issueList.items[0].id);
    await click(t("Добавить текст","Add text"));
    await click(t("Добавить рамку","Add rectangle"));
    await expect(page.locator(".canvas-element")).toHaveCount(3);
    await expect(page.locator(".page-links").filter({hasText:t("Пересечения на полосах","Pages with overlaps")})).toHaveCount(0);
    await click(t("Отменить действие","Undo"));
    await click(t("Отменить действие","Undo"));
    await expect(page.locator(".canvas-element")).toHaveCount(1);
    const sample=await page.context().newPage()
    await sample.setContent('<style>@page{size:A4;margin:0}body{margin:20mm}</style><p>Тест PDF</p><canvas width="240" height="120"></canvas>')
    await sample.evaluate(()=>{const ctx=document.querySelector("canvas")!.getContext("2d")!;ctx.fillStyle="green";ctx.fillRect(0,0,240,120)})
    const buffer=await sample.pdf({preferCSSPageSize:true,printBackground:true})
    await sample.close()
    await page.locator(".layout-toolbar select").first().selectOption("2")
    await click(t("Импорт PDF","Import PDF"))
    await page.locator("dialog input[type=file]").setInputFiles({name:"layout.pdf",mimeType:"application/pdf",buffer})
    await click(t("Разобрать страницу","Analyze page"))
    await click(t("Заменить полосу","Replace page"))
    await expect(page.locator(".canvas-element.image")).toHaveCount(1)
    await page.locator(".layers button").filter({hasText:"Тест PDF"}).click()
    await page.locator(".layout-tools textarea").fill("Новая строка")
    await expect(page.locator(".layout-tools [role=alert]")).toBeVisible()
    await page.locator(".geometry input").nth(2).fill("90")
    await expect(page.locator(".layout-tools [role=alert]")).toHaveCount(0)
    await page.locator(".bind-ad").selectOption({index:1})
    await expect(page.locator(".canvas-element.ad")).toHaveCount(1)
    await click(t("Отменить действие","Undo"))
    await expect(page.locator(".canvas-element.text")).toHaveText("Новая строка")
    await click(t("Сохранить версию","Save version"))
    await expect(page.getByText(t("Версия макета сохранена.","Layout version saved."))).toBeVisible()
    await page.reload()
    await page.locator(".layout-toolbar select").first().selectOption("2")
    await expect(page.locator(".canvas-element.text")).toHaveText("Новая строка")
    await page.locator(".layers button").filter({hasText:"Новая строка"}).click()
    await expect(page.locator(".geometry input").nth(2)).toHaveValue("90")
    const importedProof=page.waitForEvent("download",{timeout:15000})
    await click(t("Пробный PDF полосы · 3","Page proof PDF · 3"))
    const printed=await importedProof
    expect(await printed.failure()).toBeNull()
    if(process.env.PRESSDESK_IMPORT_PROOF) await printed.saveAs(process.env.PRESSDESK_IMPORT_PROOF)
    await nav(t("Заказы выпуска","Issue orders"));
    await expect(page.locator("button.line").filter({hasText:order.number})).toBeVisible();
    await field(t("Коммерческий статус","Commercial status")).selectOption("draft");
    await expect(page.locator("button.line").filter({hasText:order.number})).toHaveCount(0);
    await page.goto(url+"/#/orders");
    await page.reload();
    const state = await (await request.get(api + issue + "/layout")).json();
    for (const [index, p] of state.document.pages.entries()) {
      if (p.artwork){expect(p.number).toBe(16);continue}
      const ad = state.ads[index];
      const base = { id: randomUUID(), x: 15, y: 15 };
      p.elements = [
        ad
          ? {
              ...base,
              kind: "ad",
              appearanceId: ad.id,
              width: ad.width,
              height: ad.height,
            }
          : {
              ...base,
              kind: "text",
              text: "Полоса " + p.number,
              fontSize: 14,
              width: 100,
              height: 30,
            },
      ];
    }
    const save = () =>
      write(
        issue + "/layout",
        { document: state.document, version: state.version },
        "PUT",
      );
    const results = await Promise.all([save(), save()]);
    expect(results.map((r) => r.status()).sort()).toEqual([200, 409]);
    for(const o of [order,free])await transitionOrder(o.number,t("Отметить вёрстку","Mark as laid out"))
    await transitionIssue(t("Передать на корректуру","Send for proofing"))
    for(const o of [order,free])await transitionOrder(o.number,t("Отметить проверку","Mark as checked"))
    await transitionIssue(t("Одобрить для печати","Approve for print"))
    await page.reload()
    await click(t("Открыть вёрстку и PDF","Open layout and PDF"))
    for (let i = 0; i < 2; i++) {
      const response=page.waitForResponse(r=>r.request().method()==="POST" && r.url().endsWith("/exports"))
      await click(i?t("Повторить экспорт PDF","Export PDF again"):t("Создать PDF","Create PDF"))
      const pdf=await (await response).json()
      await expect(page.locator(".layout-check a")).toHaveCount(i+1)
      expect(pdf.pages).toBe(16);
      const download = await request.get(url + pdf.downloadUrl);
      expect((await download.body()).subarray(0, 5).toString()).toBe("%PDF-");
    }
    expect(
      (await (await request.get(api + issue + "/layout")).json()).exports,
    ).toHaveLength(2);
    expect(
      (
        await write(placement(order) + "/status", {
          version: 4,
          status: "published",
        })
      ).status(),
    ).toBe(409);
    await transitionIssue(t("Подтвердить выход выпуска","Confirm issue publication"))
    for(const o of [order,free]){
      await transitionOrder(o.number,t("Подтвердить публикацию","Confirm publication"))

      await transitionOrder(o.number,t("Завершить заказ","Complete order"))
    }
    await transitionIssue(t("Архивировать выпуск","Archive issue"))
    expect((await (await request.get(api+issue)).json()).issue.status).toBe("archived")
  }
  await nav(t("Роли и права", "Roles and permissions"));
  await click(t("Создать роль", "Create role"));
  await field(t("Название", "Name")).fill("Корректор");
  await field(t("Просматривать издания", "View publications")).check();
  await save();
  await nav(t("Сотрудники", "Employees"));
  await click(t("Добавить сотрудника", "Add employee"));
  await field(t("Имя и фамилия", "Full name")).fill("Иван Соколов");
  await field(t("Электронная почта", "Email")).fill("reader@example.org");
  await field(t("Пароль", "Password")).fill(pass);
  await field("Корректор").check();
  await save();
  await expect(page.getByText("Иван Соколов")).toBeVisible();
  await nav(t("Журнал действий", "Audit log"));
  await expect(
    page.getByText(t("Создание сотрудника", "Employee created")),
  ).toBeVisible();
  await page.locator("button.line").first().click()
  await page.getByText(t("Технические сведения","Technical details")).click()
  await expect(page.locator("dialog pre")).toBeVisible()
  await page.keyboard.press("Escape")
  if(process.env.PRESSDESK_CHROMIUM_PATH){
   await expect(page.getByText(t("Экспорт выпуска в PDF","Issue exported to PDF")).first()).toBeVisible()
   await click(t("Показать ещё","Show more"))
   await expect.poll(()=>page.locator("button.line").count()).toBeGreaterThan(30)
  }
  await page.locator("nav a[href$='/help']").click()
  const topics=page.locator("article nav button")
  const count=await topics.count()
  expect(count).toBeGreaterThanOrEqual(9)
  for(let i=0;i<count;i++){
    const button=topics.nth(i)
    const title=await button.innerText()
    await button.click()
    await expect(page.locator(".help-article h2")).toHaveText(title.trim())
  }
  await nav(t("Сотрудники","Employees"))
  await click(t("Выйти", "Sign out"));
  await page
    .getByText(t("Как получить доступ?", "How do I get access?"))
    .click();
  await expect(page.locator(".login-guidance p")).toContainText(
    t("Сотрудники", "Employees"),
  );
  await field(t("Электронная почта", "Email")).fill("reader@example.org");
  await field(t("Пароль", "Password")).fill(pass);
  await click(t("Войти", "Sign in"));
  await expect(page.getByText(publicationName)).toBeVisible();
  await expect(
    page.getByRole("link", { name: t("Клиенты", "Customers") }),
  ).toHaveCount(0);
  await expect(
    page.getByRole("link", { name: t("Блоки и тарифы", "Blocks and tariffs") }),
  ).toHaveCount(0);
  await expect(
    page.getByRole("link", { name: t("Сотрудники", "Employees") }),
  ).toHaveCount(0);
  await expect(
    page.getByText(t("Добавить издание", "Add publication")),
  ).toHaveCount(0);
  await nav(t("Выпуски", "Issues"));
  await click(t("Посмотреть расписание", "View schedule"));
  await expect(
    page.getByRole("combobox", { name: t("Периодичность", "Frequency") }),
  ).toBeDisabled();
  await page.keyboard.press("Escape");
  await expect(
    page.getByRole("button", { name: t("Новый выпуск", "New issue") }),
  ).toHaveCount(0);
  await nav(t("Издания", "Publications"));
  await page.setViewportSize({ width: 390, height: 844 });
  await page.getByText(publicationName).click();
  await expect(field(t("Название", "Name"))).toBeDisabled();
  expect(
    await page.evaluate(() => document.documentElement.scrollWidth),
  ).toBeLessThanOrEqual(390);
  await page.keyboard.press("Escape");
  await click(t("Меню", "Menu"));
  await page
    .getByRole("link", { name: t("Справка", "Help") })
    .first()
    .click();
  await expect(
    page.getByRole("heading", {
      name: t("Руководство и справка", "Guide and help"),
    }),
  ).toBeVisible();
  expect(
    await page.evaluate(() => document.documentElement.scrollWidth),
  ).toBeLessThanOrEqual(390);
  if (process.env.PRESSDESK_HELP_CAPTURE)
    await page.screenshot({ path: "../.local-data/help-mobile-review.png" });
  await page
    .getByRole("combobox", { name: t("Тема", "Topic") })
    .selectOption("payments");
  await expect(
    page.getByRole("heading", {
      name: t("Тестовые платежи", "Simulated payments"),
    }),
  ).toBeVisible();
});
