import { test, expect, type Page } from '@playwright/test'
async function settings(page: Page, section: string) {
  await page.getByRole('button', { name: '用户菜单' }).click()
  await page.locator('#user-dropdown').getByRole('button', { name: section, exact: true }).click()
  await expect(
    page
      .getByRole('dialog', { name: '个人设置' })
      .getByRole('heading', { name: section === '账号与安全' ? '密码修改' : section }),
  ).toBeVisible()
}
async function checkSendButton(page: Page) {
  const send = page.getByRole('button', { name: '发送', exact: true })
  await expect(send).toBeEnabled()
  await expect(send).toHaveCSS('height', '34px')
  await expect(send).toHaveCSS('border-radius', '8px')
  const plane = send.locator('svg')
  await expect(plane).toHaveClass(/lucide-send/)
  await expect(plane).toHaveCSS('transform', 'none')
  await expect(plane).toHaveCSS('stroke-linecap', 'round')
  await expect(plane).toHaveCSS('stroke-linejoin', 'round')
  const sendRect = (await send.boundingBox())!
  expect((await plane.boundingBox())!.x).toBeGreaterThan(sendRect.x + sendRect.width / 2)
}
async function checkQuickMessageAlignment(page: Page) {
  const field = (await page.getByPlaceholder('向学习助手提问…').boundingBox())!
  const rows = await page.getByRole('group', { name: '快捷消息' }).evaluate((group) => {
    const bounds = new Map<number, { left: number; right: number }>()
    for (const button of group.querySelectorAll('button')) {
      const { top, left, right } = button.getBoundingClientRect()
      bounds.set(top, { left: bounds.get(top)?.left ?? left, right })
    }
    return [...bounds.values()]
  })
  expect(rows.length).toBeGreaterThan(0)
  for (const row of rows)
    expect(Math.abs((row.left + row.right) / 2 - (field.x + field.width / 2))).toBeLessThan(1)
}
async function checkHomeAlignment(page: Page) {
  const task = page.locator('.task-column > .card').first()
  const plan = page.locator('.columns article').first()
  await expect(plan).toBeVisible()
  const card = (await plan.boundingBox())!
  const arrow = (await plan.locator('.task-arrow').boundingBox())!
  const progress = (await plan.locator('.spread').boundingBox())!
  expect(arrow.x).toBeGreaterThan(progress.x + progress.width)
  expect(Math.abs(arrow.y + arrow.height / 2 - (card.y + card.height / 2))).toBeLessThan(1)
  await expect(task).toBeVisible()
  expect((await task.boundingBox())!.y).toBe((await plan.boundingBox())!.y)
}
async function setup(page: Page) {
  const errors: string[] = []
  page.on('pageerror', (e) => {
    errors.push(e.message)
    console.error(e.message)
  })
  await page.goto('/')
  const button = (name: string) => page.getByRole('button', { name, exact: true })
  await expect(button('登录')).toBeVisible()
  await page.screenshot({ path: test.info().outputPath('login.png') })
  await button('注册帐号').click()
  await page.getByPlaceholder('name@example.com').fill('student' + Date.now() + '@example.com')
  await button('获取验证码').click()
  await expect(page.getByPlaceholder('输入邮件中的验证码')).not.toHaveValue('')
  await page.getByPlaceholder('至少 8 位').fill('test-pass123')
  await button('创建帐号').click()
  await expect(button('用户菜单')).toBeVisible()
  return { button, errors }
}
test('course, reading, fail, remediate, retest and graph', async ({ page }) => {
  const { button, errors } = await setup(page)
  await page.screenshot({ path: test.info().outputPath('dashboard.png') })
  await settings(page, '模型配置')
  await page.getByPlaceholder('https://api.openai.com/v1').fill('http://127.0.0.1:18096/v1')
  await page.getByPlaceholder('模型 ID').fill('slow-paper')
  await button('验证并启用').click()
  await expect(page.getByText('已启用', { exact: true })).toBeVisible()
  await button('关闭设置').click()
  await button('学习资料').click()
  await button('创建资料库').click()
  await page.locator('dialog input').fill('数学')
  await button('确认').click()
  await button('打开资料库 数学').click()
  await expect(button('上传资料')).toBeVisible()
  await page.locator('input[type=file]').setInputFiles({
    name: '概率.md',
    mimeType: 'text/markdown',
    buffer: Buffer.from('# 条件概率\n样本空间\n条件概率等于联合概率除以条件的概率。\n第二章 独立性'),
  })
  await button('创建课程').click()
  await button('生成课程草稿').click()
  await button('确认课程').click()
  await page.getByLabel('每日学习分钟数').fill('15')
  await button('预览计划').click()
  await button('确认并开始计划').click()
  await settings(page, '个人信息')
  await page.getByLabel('昵称').fill('小林')
  await button('保存个人信息').click()
  await expect(page.locator('.settings-modal-shell').getByText('个人信息已保存')).toBeVisible()
  await button('关闭设置').click()
  await page.locator('aside.rail').getByRole('button', { name: '学习首页' }).click()
  await expect(page.locator('.toast')).toHaveCount(0)
  const sidebar = page.locator('aside.rail')
  await page.mouse.move(720, 24)
  await checkHomeAlignment(page)
  await page.screenshot({ path: test.info().outputPath('home-study.png') })
  await button('收起侧边栏').click()
  await expect(sidebar).toHaveCSS('width', '48px')
  await page.mouse.move(720, 24)
  await page.screenshot({ path: test.info().outputPath('sidebar-compact.png'), animations: 'disabled' })
  await button('学习资料').hover()
  await expect(button('学习资料').locator('.nav-label')).toHaveCSS('opacity', '1')
  await page.screenshot({ path: test.info().outputPath('sidebar-hint.png') })
  await page.locator('.task-row .task-title').first().click()
  await expect(page.locator('.line[data-n="3"]')).toBeVisible()
  await button('首页').click()
  await page.locator('.recent button').first().press('Enter')
  await expect(sidebar).toHaveCount(0)
  const line = page.locator('.line[data-n="3"]')
  await expect(line).toBeVisible()
  const entries = page.locator('.desk aside:first-child > button.hit')
  await expect(entries).toHaveCount(2)
  await expect(entries.first()).toHaveText('条件概率学习中已完成 0/3')
  await expect(entries.last()).toHaveText('独立性未开始')
  await expect(button('上一章')).toBeDisabled()
  await button('下一章').click()
  await expect(entries.last()).toHaveAttribute('aria-current', 'page')
  await expect(page.locator('.text h1')).toHaveText('独立性')
  await expect(button('下一章')).toBeDisabled()
  await button('上一章').press('Enter')
  await expect(entries.first()).toHaveAttribute('aria-current', 'page')
  await expect(button('上一章')).toBeDisabled()
  await expect(line).toBeVisible()
  await button('字号').press('Enter')
  await button('深色').click()
  await expect(page.locator('.reading')).toHaveAttribute('data-theme', '3')
  await button('宽松').click()
  await page.getByLabel('显示段落编号').uncheck()
  await expect(line.locator('small')).toHaveCount(0)
  await expect(line).toHaveCSS('font-size', '16px')
  for (let i = 0; i < 3; i++) await button('缩小字号').click()
  await expect(line).toHaveCSS('font-size', '10px')
  await expect(button('缩小字号')).toBeDisabled()
  for (let i = 0; i < 10; i++) await button('放大字号').click()
  await expect(line).toHaveCSS('font-size', '30px')
  await expect(button('放大字号')).toBeDisabled()
  await button('恢复默认').click()
  await page.keyboard.press('Escape')
  await expect(button('字号')).toBeFocused()
  await expect(line).toHaveCSS('font-size', '16px')
  await expect(line.locator('small')).toBeVisible()
  const handle = page.getByRole('separator', { name: '调整目录宽度' })
  const width = Number(await handle.getAttribute('aria-valuenow'))
  await handle.press('ArrowRight')
  await expect(handle).toHaveAttribute('aria-valuenow', String(width + 12))
  await handle.press('ArrowLeft')
  await page.keyboard.press('Alt+f')
  await expect(page.locator('.desk aside')).toHaveCount(0)
  await page.keyboard.press('Escape')
  await expect(page.locator('.desk aside')).toHaveCount(2)
  await page.setViewportSize({ width: 940, height: 640 })
  await button('更多').click()
  await expect(page.locator('.reader-extra button')).toHaveText(['原文', '高亮', '书签', '笔记'])
  await button('原文').click()
  await expect(page.locator('dialog .target')).toBeVisible()
  await button('关闭').click()
  await expect(page.locator('.reader-bar')).toHaveCSS('height', '56px')
  await page.setViewportSize({ width: 1366, height: 860 })
  await expect(button('学习工具')).toHaveCount(0)
  await button('专注').click()
  const selectText = async () => {
    const rect = await line.boundingBox()
    if (!rect) throw Error('missing passage')
    await page.mouse.move(rect.x + 42, rect.y + 24)
    await page.mouse.down()
    await page.mouse.move(rect.x + 115, rect.y + 24, { steps: 5 })
    await page.mouse.up()
    await expect(button('高亮')).toBeVisible()
  }
  await selectText()
  await expect(page.locator('.help')).toHaveCount(0)
  await page.keyboard.press('Tab')
  await expect(button('高亮')).toBeFocused()
  await page.keyboard.press('Escape')
  await expect(button('高亮')).toHaveCount(0)
  await selectText()
  await button('高亮').click()
  await expect(line.locator('mark')).toBeVisible()
  await selectText()
  await page.locator('.selection-actions').getByText('笔记').click()
  await page.locator('dialog input').fill('复习定义')
  await button('确认').click()
  await button('目录').click()
  await expect(page.locator('.desk aside').first()).not.toContainText('复习定义')
  await button('更多').press('Enter')
  await expect(button('原文')).toBeFocused()
  await page.keyboard.press('ArrowDown')
  await expect(button('高亮')).toBeFocused()
  await page.keyboard.press('Enter')
  await page.locator('dialog[open] .hit').first().click()
  await button('更多').click()
  for (const kind of ['书签', '笔记']) {
    await button(kind).click()
    const add = button('添加' + kind)
    await expect(add).toBeVisible()
    await expect(add).not.toBeFocused()
    await expect(add).toHaveCSS('outline-style', 'none')
    await expect(add).toHaveCSS('text-decoration-line', 'none')
    await page.keyboard.press('Escape')
    await expect(button(kind)).toBeFocused()
  }
  await button('笔记').press('Enter')
  await expect(button('添加笔记')).toBeFocused()
  await page.keyboard.press('ArrowDown')
  await expect(button('查看笔记')).toBeFocused()
  await page.keyboard.press('Enter')
  await expect(page.getByText(/笔记 ¶3 复习定义/)).toBeVisible()
  await page.keyboard.press('Escape')
  await expect(button('更多')).toBeFocused()
  await selectText()
  await button('问助手').click()
  await expect(page.getByPlaceholder('向学习助手提问…')).toBeFocused()
  const quote = page.locator('.question-quote')
  await expect(quote.locator('blockquote')).not.toBeEmpty()
  await expect(quote.locator(':scope > svg')).toHaveCount(0)
  const draft = page.getByPlaceholder('向学习助手提问…')
  await draft.fill('条件概率')
  for (const method of ['mouse', 'keyboard']) {
    if (method === 'mouse') await button('取消引用').click()
    else await button('取消引用').press('Enter')
    await expect(quote).toHaveCount(0)
    await expect(draft).toBeFocused()
    await expect(draft).toHaveValue('条件概率')
    await selectText()
    await button('问助手').click()
  }
  await page.getByPlaceholder('向学习助手提问…').fill('条件概率')
  await checkQuickMessageAlignment(page)
  const help = page.locator('.help')
  await expect(help.locator('[role=combobox], .attachments, .attach')).toHaveCount(0)
  await expect(help.getByText('今天想弄懂什么？')).toBeVisible()
  await button('举例说明').click()
  await expect(help.locator('.suggestions button')).toHaveCount(3)
  await help.locator('.suggestions button').first().press('Enter')
  await expect(page.getByPlaceholder('向学习助手提问…')).toHaveValue(
    '条件概率\n请结合实际生活中的例子，帮助我理解相关知识。',
  )
  await expect(quote).toBeVisible()
  await quote.screenshot({ path: '../.build/quote.png' })
  await checkSendButton(page)
  await button('发送').click()
  await expect(help.locator('.byline').first()).toHaveText('LearnMind')
  await expect(help.locator('.quick-messages')).toHaveCount(0)
  await expect(help.locator('.answer-bubble').first()).toHaveCSS('border-top-left-radius', '3px')
  await button('快捷提问').click()
  await button('举例说明').press('ArrowDown')
  await expect(button('梳理知识框架')).toBeFocused()
  await button('快捷提问').click()
  await draft.fill('后续问题')
  await button('重新生成').click()
  await expect(help.locator('.message-actions')).toHaveCount(2)
  await expect(draft).toHaveValue('后续问题')
  await expect(help.locator('.references .hit').first()).toBeHidden()
  await help.locator('.references summary').first().click()
  await help.locator('.references .hit').first().click()
  await expect(page.locator('dialog[open]')).toHaveCount(0)
  await page.screenshot({ path: test.info().outputPath('reader.png') })
  await button('更多').click()
  await button('书签').click()
  await button('添加书签').click()
  await expect(page.locator('.pending')).toHaveCount(0)
  await button('更多').click()
  await button('书签').click()
  await button('查看书签').click()
  await page.getByText(/书签 ¶/).click()
  await page.setViewportSize({ width: 940, height: 640 })
  await button('更多').click()
  await button('书签').click()
  await button('查看书签').click()
  await page.locator('dialog[open]').getByText('删除').click()
  await expect(page.getByText('本章暂无书签')).toBeVisible()
  await button('关闭').click()
  await page.setViewportSize({ width: 1366, height: 860 })
  await button('开始测验').click()
  await button('确认').click()
  await expect(button('组卷中…')).toBeDisabled()
  await expect(page.locator('.pending,dialog[open]')).toHaveCount(0)
  await button('下一章').click()
  await expect(page.locator('.text h1')).toHaveText('独立性', { timeout: 2000 })
  await button('上一章').click()
  await expect(button('组卷中…')).toBeDisabled()
  await button('更多').click()
  await button('书签').click()
  await button('添加书签').click()
  await expect(page.locator('.pending')).toHaveCount(0, { timeout: 1500 })
  await expect(button('继续答题')).toBeEnabled({ timeout: 15000 })
  await button('继续答题').click()
  await expect(page.getByText('交卷', { exact: true })).toBeVisible()
  await expect(sidebar).toHaveCSS('width', '48px')
  await expect(sidebar.getByRole('button', { name: '学习助手' })).toHaveCount(0)
  await button('展开侧边栏').click()
  await expect(sidebar).toHaveCSS('width', '260px')
  await page.context().setOffline(true)
  await page.locator('.choice').first().click()
  await expect(button('重试保存')).toBeVisible()
  await expect(button('交卷')).toHaveCount(0)
  await page.context().setOffline(false)
  await button('重试保存').click()
  await expect(page.getByText(/已同步/)).toBeVisible()
  await page.locator('aside.rail').getByRole('button', { name: '测验记录' }).click()
  await button('打开').first().click()
  await expect(page.locator('.choice input:checked')).toHaveCount(1)
  await page.reload()
  await expect(page.locator('.choice input:checked')).toHaveCount(1)
  await button('交卷').click()
  await button('确认').click()
  await button('回读与补习').click()
  await button('已复习').click()
  await button('重新测验').click()
  await button('确认').click()
  await expect(button('继续答题')).toBeEnabled({ timeout: 15000 })
  await button('继续答题').click()
  await expect(button('交卷')).toBeVisible()
  const choices = page.locator('.choice').filter({ hasText: '正确陈述' })
  const count = await choices.count()
  for (let i = 0; i < count; i++) {
    await choices.nth(i).click()
    await expect(page.getByText(/已同步/)).toBeVisible()
  }
  await button('交卷').click()
  await button('确认').click()
  await expect(page.getByText(/任务已完成/)).toBeVisible()
  await button('知识图谱').click()
  const graph = page.getByRole('group', { name: '概率入门知识图谱' })
  const nodes = graph.getByRole('button')
  await expect(nodes).toHaveCount(4)
  await expect(graph.locator('polyline')).toHaveCount(3)
  await expect(graph.getByText(/答对/).first()).toBeVisible()
  await nodes.nth(1).click()
  await expect(page.getByText('事件的含义')).toBeVisible()
  await nodes.nth(2).press('Enter')
  await expect(page.getByText('前置知识点 · 事件')).toBeVisible()
  await button('缩小图谱').click()
  await expect(button('恢复原始大小')).toHaveText('80%')
  await button('恢复原始大小').click()
  await expect(page.getByText('所属章节 · 第 1 章 条件概率')).toBeVisible()
  await nodes.nth(3).click()
  await expect(page.getByText('所属章节 · 第 2 章 独立性')).toBeVisible()
  const graphMenu = button('更多操作 独立性')
  await graphMenu.press('Enter')
  const resume = page.getByRole('menuitem', { name: '继续学习' })
  await expect(resume).toBeFocused()
  await page.keyboard.press('ArrowDown')
  await expect(page.getByRole('menuitem', { name: '专项练习' })).toBeFocused()
  await page.keyboard.press('Escape')
  await expect(graphMenu).toBeFocused()
  await graphMenu.click()
  await page.getByRole('menuitem', { name: '专项练习' }).click()
  await expect(button('生成练习')).toBeVisible()
  await button('关闭').click()
  await graphMenu.click()
  await resume.click()
  await expect(page.locator('.reader-title b')).toHaveText('独立性')
  await button('首页').click()
  await expect(page.getByText('25%')).toBeVisible()
  await button('学习资料').click()
  await button('更多操作 数学').click()
  await page.getByRole('menuitem', { name: '删除库' }).click()
  await button('确认删除').click()
  await expect(button('打开资料库 数学')).toHaveCount(0)
  await page.locator('aside.rail').getByRole('button', { name: '测验记录' }).click()
  await expect(page.locator('.listItem')).toHaveCount(2)
  await button('打开').first().click()
  await expect(page.getByText(/任务已完成/)).toBeVisible()
  await expect(page.getByText('来源已删除', { exact: true })).toHaveCount(5)
  expect(errors).toEqual([])
})
test('upload real PDF, text and invalid Word, preview, delete', async ({ page }) => {
  const { button, errors } = await setup(page)
  await button('学习资料').click()
  await button('创建资料库').click()
  await page.locator('dialog input').fill('Test')
  await button('确认').click()
  await button('打开资料库 Test').click()
  await expect(button('上传资料')).toBeVisible()
  const source = await page.context().newPage()
  await source.setContent('<h1>Probability</h1><p>Repeated</p><p style="break-before:page">Repeated</p>')
  const file = await source.pdf()
  await source.close()
  await page.locator('input[type=file]').setInputFiles([
    { name: 'math.pdf', mimeType: 'application/pdf', buffer: file },
    { name: 'math.txt', mimeType: 'text/plain', buffer: Buffer.from('probability') },
    { name: 'broken.docx', mimeType: 'application/octet-stream', buffer: Buffer.from('broken') },
  ])
  await expect(page.locator('.badge').filter({ hasText: '已就绪' })).toHaveCount(2, { timeout: 12000 })
  await expect(button('重试')).toBeVisible()
  await button('更多操作 math.pdf').click()
  await page.getByRole('menuitem', { name: '预览' }).click()
  await expect(page.locator('dialog input').first()).toBeEnabled()
  await page.locator('dialog input').first().fill('2')
  await page.locator('dialog input').first().blur()
  await expect(page.locator('dialog .target')).toContainText('P2')
  await button('关闭').click()
  await button('返回资料库列表').click()
  await button('更多操作 Test').click()
  await page.getByRole('menuitem', { name: '删除库' }).click()
  await button('确认删除').click()
  await expect(page.getByText('把教材放在一起')).toBeVisible()
  expect(errors).toEqual([])
})

test('Model validation, document lifecycle, assistant chat, course plan, practice and account preferences', async ({
  page,
}) => {
  const { button, errors } = await setup(page)
  await settings(page, '模型配置')
  const apiKey = page.locator('input[autocomplete=new-password]').first()
  await page.getByPlaceholder('https://api.openai.com/v1').fill('http://127.0.0.1:18096/v1')
  await page.getByPlaceholder('模型 ID').fill('fixture')
  await apiKey.fill('incorrect')
  await button('测试连接').click()
  await expect(page.locator('.connection-result')).toContainText('认证失败（HTTP 401）')
  await apiKey.fill('sample-key')
  await button('验证并启用').click()
  await expect(page.getByText('已启用', { exact: true })).toBeVisible()
  await expect(apiKey).toHaveValue('')
  await button('个人信息').click()
  await page.getByLabel('昵称').fill('小林')
  await button('保存个人信息').click()
  await button('关闭设置').click()
  await button('学习资料').click()
  await button('创建资料库').click()
  await page.locator('dialog input').fill('物理')
  await button('确认').click()
  await button('打开资料库 物理').click()
  await expect(button('上传资料')).toBeVisible()
  await page.locator('input[type=file]').setInputFiles({
    name: 'test.md',
    mimeType: 'text/markdown',
    buffer: Buffer.from('# 条件概率\n事件\n条件概率等于联合概率除以条件的概率。\n独立性'),
  })
  await button('创建课程').click()
  await button('生成课程草稿').click()
  await button('确认课程').click()
  await expect(page.getByLabel('每日学习分钟数')).toBeVisible()
  await button('关闭').click()
  await button('学习助手').click()
  await expect(page.locator('main h1')).toHaveText('学习助手')
  await expect(page.locator('dialog[open]')).toHaveCount(0)
  await page.getByPlaceholder('向学习助手提问…').fill('每天学 30 分钟，安排学习计划')
  await button('发送').click()
  await expect(page.locator('.messages article b')).toHaveText('每天学 30 分钟，安排学习计划')
  await expect(button('删除对话')).toBeVisible()
  await expect(button('删除对话').locator('svg')).toHaveCSS('width', '14px')
  await button('删除对话').click()
  await expect(page.getByText('删除这条提问和回答？')).toBeVisible()
  await page.keyboard.press('Escape')
  await expect(button('删除对话')).toBeVisible()
  await expect(page.locator('main h1')).toHaveText('条件概率的定义与应用')
  await button('新对话').click()
  await page.getByPlaceholder('向学习助手提问…').fill('如何理解条件概率？')
  await button('发送').click()
  await expect(button('删除对话')).toBeVisible()
  await page.locator('.references summary').first().click()
  await expect(page.locator('.messages .hit').first()).toBeVisible()
  await page.screenshot({ path: test.info().outputPath('assistant-thread.png') })
  await button('我的课程').click()
  const menuButton = page.locator('.course-footer .more')
  await expect(button('从资料建课')).toHaveCount(0)
  await expect(page.getByRole('menuitem')).toHaveCount(0)
  await expect(page.locator('.course-card')).not.toContainText('课程目录')
  await menuButton.press('Enter')
  await expect(page.getByRole('menuitem', { name: '课程目录' })).toBeFocused()
  await page.keyboard.press('Enter')
  const outline = page.getByRole('dialog')
  await expect(outline.locator('li').first()).toContainText('条件概率')
  await expect(outline.locator('li small').first()).toContainText('独立性')
  await page.keyboard.press('Escape')
  await expect(menuButton).toBeFocused()
  await menuButton.press('Enter')
  await expect(page.getByRole('menuitem')).toHaveText([
    '课程目录',
    '编辑副本',
    '重新生成',
    '章节练习',
    '制定计划',
  ])
  await page.keyboard.press('ArrowDown')
  await expect(page.getByRole('menuitem', { name: '编辑副本' })).toBeFocused()
  await page.keyboard.press('Escape')
  await expect(menuButton).toBeFocused()
  await menuButton.click()
  await page.getByRole('menuitem', { name: '制定计划' }).click()
  await page.getByLabel('每日学习分钟数').fill('30')
  await button('预览计划').click()
  await button('确认并开始计划').click()
  await expect(page.getByText('已完成 0 / 2')).toBeVisible()
  await button('进入学习').click()
  await button('练习').click()
  await button('生成练习').click()
  await expect(page.locator('.pending,dialog[open]')).toHaveCount(0)
  await expect(page.locator('.reader')).toBeVisible()
  await page
    .locator('.reader-bar')
    .getByRole('button', { name: /生成任务/ })
    .click()
  await page
    .locator('.job')
    .filter({ hasText: '试卷与复核' })
    .first()
    .getByRole('button', { name: '打开结果' })
    .click()
  await button('交卷').click()
  await button('确认').click()
  await expect(page.getByText(/练习不计入任务进度/)).toBeVisible()
  await expect(page.locator('article').getByRole('button', { name: '学习首页' })).toHaveCount(0)
  await expect(button('返回测验记录').locator('svg.lucide-chevron-left')).toBeVisible()
  await button('返回测验记录').click()
  await expect(page.getByRole('heading', { name: '测验记录' })).toBeVisible()
  const badge = (await page.locator('.listItem .badge').first().boundingBox())!
  const open = (await button('打开').first().boundingBox())!
  expect(open.height).toBe(badge.height)
  expect(open.y).toBe(badge.y)
  await button('打开').first().click()
  await button('收藏试题').first().click()
  await expect(button('取消收藏')).toBeVisible()
  await button('纠错反馈').first().click()
  await page.locator('dialog input').fill('请核对题意')
  await button('确认').click()
  await expect(page.getByText(/复核前/)).toBeVisible()
  await page.locator('aside.rail').getByRole('button', { name: '学习首页' }).click()
  await expect(page.getByText('已完成 0 / 2')).toBeVisible()
  await settings(page, '模型配置')
  await button('删除').click()
  await button('确认').click()
  await expect(page.getByText('未启用', { exact: true })).toBeVisible()
  await button('关闭设置').click()
  await button('用户菜单').click()
  await button('退出登录').click()
  await expect(button('登录')).toBeVisible()
  expect(errors).toEqual([])
})

test('refresh a running generation and open the draft from courses', async ({ page }) => {
  const { button, errors } = await setup(page)
  await settings(page, '模型配置')
  await page.getByPlaceholder('https://api.openai.com/v1').fill('http://127.0.0.1:18096/v1')
  await page.getByPlaceholder('模型 ID').fill('slow-fixture')
  await button('验证并启用').click()
  await expect(page.getByText('已启用', { exact: true })).toBeVisible()
  await button('关闭设置').click()
  await button('学习资料').click()
  await button('创建资料库').click()
  await page.locator('dialog input').fill('学习')
  await button('确认').click()
  await button('打开资料库 学习').click()
  await expect(button('上传资料')).toBeVisible()
  await page.locator('input[type=file]').setInputFiles({
    name: '入门.md',
    mimeType: 'text/markdown',
    buffer: Buffer.from('# 概率\n样本空间\n条件概率等于联合概率除以条件的概率。\n独立性'),
  })
  await button('创建课程').click()
  await button('生成课程草稿').click()
  await button('取消生成').click()
  await expect(button('重试')).toBeVisible()
  await button('重试').click()
  await button('转到后台').click()
  await page.reload()
  await page.getByRole('button', { name: /生成任务/ }).click()
  await expect(page.locator('main h1')).toHaveText('生成任务')
  await expect(page.locator('dialog[open]')).toHaveCount(0)
  await expect(page.locator('.job b')).toHaveText('课程草稿 · 已生成', { timeout: 12000 })
  await expect(page.locator('.job button')).toHaveText(['删除记录'])
  await page.reload()
  await expect(page.locator('main h1')).toHaveText('生成任务')
  await expect(page.locator('dialog[open]')).toHaveCount(0)
  await page.screenshot({ path: test.info().outputPath('generation-tasks.png') })
  await expect(page.locator('.job button')).toHaveText(['删除记录'])
  const remove = button('删除记录')
  await remove.click()
  await expect(page.getByRole('dialog')).toContainText('只删除记录，不删除课程或试卷结果')
  await page.keyboard.press('Escape')
  await expect(remove).toBeFocused()
  await remove.press('Enter')
  await button('确认').click()
  await expect(page.getByText('暂无生成任务')).toBeVisible()
  await page.reload()
  await expect(page.getByText('暂无生成任务')).toBeVisible()
  await button('我的课程').click()
  await page.locator('.course-footer .more').click()
  await expect(page.getByRole('menuitem')).toHaveText(['课程目录', '编辑草稿', '重新生成'])
  await page.getByRole('menuitem', { name: '课程目录' }).click()
  await expect(page.getByRole('dialog').locator('li').first()).toContainText('条件概率')
  await button('关闭').click()
  await page.locator('.course-footer .more').click()
  await page.getByRole('menuitem', { name: '编辑草稿' }).click()
  await expect(button('确认课程')).toBeVisible()
  expect(errors).toEqual([])
})

test('password rotation, recovery and account removal', async ({ page }) => {
  const { button, errors } = await setup(page)
  await settings(page, '个人信息')
  const form = page.locator('.settings-modal-shell form')
  await expect(form.locator('header + .identity + .account-details')).toBeVisible()
  await expect(form.getByText('个人资料与学习偏好')).toHaveCount(0)
  await expect(form.locator('button.primary + dl:last-child .edit-password')).toBeVisible()
  const info = page.locator('.account-details dd')
  await expect(info.nth(0)).toHaveText(/^[a-f0-9-]{36}$/)
  await expect(info.nth(3)).toHaveText(/\d{4}\/\d{2}\/\d{2} \d{2}:\d{2}/)
  const username = await info.nth(1).innerText()
  await expect(info.nth(2)).toHaveText(username)
  await page.screenshot({ path: test.info().outputPath('profile-info.png') })
  await button('修改密码').click()
  await expect(page.getByRole('heading', { name: '密码修改' })).toBeVisible()
  await expect(page.locator('.settings-nav button')).toHaveText(['个人信息', '模型配置', '用量记录'])
  const email = await page.locator('.settings-modal-shell header p').innerText()
  expect(username).toBe(email)
  await expect(button('导出个人数据')).toHaveCount(0)
  await page.getByLabel('当前密码').fill('test-pass123')
  await page.getByLabel('新密码').fill('changed-pass-123')
  await button('修改密码').click()
  await button('忘记密码？').click()
  await page.getByPlaceholder('name@example.com').fill(email)
  await button('获取验证码').click()
  await expect(page.getByPlaceholder('输入邮件中的验证码')).not.toHaveValue('')
  await page.getByPlaceholder('至少 8 位').fill('reset-pass-123')
  await button('重置密码').click()
  await expect(button('登录')).toBeVisible()
  await expect(page.getByText('密码已重置，请登录')).toBeVisible()
  await page.getByPlaceholder('name@example.com').fill(email)
  await page.locator('input[type=password]').fill('reset-pass-123')
  await button('登录').click()
  await settings(page, '账号与安全')
  await page.getByLabel('当前密码').fill('reset-pass-123')
  await button('注销帐号').click()
  await button('确认').click()
  await expect(button('登录')).toBeVisible()
  expect(errors).toEqual([])
})

test('home has no assistant shortcut or sidebar caption and keeps independent navigation', async ({
  page,
}) => {
  const { button, errors } = await setup(page)
  const dialog = page.locator('dialog[open]')
  const navigation = page.getByRole('navigation', { name: '一级导航' })
  await expect(navigation.getByText('工作空间', { exact: true })).toHaveCount(0)
  await expect(navigation.getByRole('button').first()).toHaveText('学习首页')
  await expect(navigation.getByRole('button', { name: '学习助手' })).toBeVisible()
  await expect(button('问问学习助手')).toHaveCount(0)
  for (const name of ['生成任务', '学习助手']) {
    await button(name).click()
    for (const refresh of [false, true]) {
      if (refresh) await page.reload()
      await expect(page.locator('main h1')).toHaveText(name)
      await expect(button(name)).toHaveAttribute('aria-current', 'page')
      await expect(button(name)).toHaveClass(/active/)
      await expect(dialog).toHaveCount(0)
    }
    if (name === '生成任务') {
      await expect(page.getByText('暂无生成任务')).toBeVisible()
      await button('刷新').click()
      await expect(page.locator('main h1')).toHaveText(name)
    }
  }
  await page.screenshot({ path: test.info().outputPath('learning-assistant.png') })
  const shortcuts = page.getByRole('group', { name: '快捷消息' })
  await expect(shortcuts.getByRole('button')).toHaveText([
    '总结重点',
    '通俗讲解',
    '举例说明',
    '梳理知识框架',
    '易错易混点',
    '考考我',
  ])
  const question = page.getByPlaceholder('向学习助手提问…')
  await checkQuickMessageAlignment(page)
  await button('总结重点').press('Enter')
  const prompts = page.getByRole('group', { name: '快捷提示词' }).getByRole('button')
  await expect(prompts).toHaveCount(3)
  await page.screenshot({ path: test.info().outputPath('assistant-prompts.png') })
  await prompts.first().press('Enter')
  await expect(question).toBeFocused()
  await expect(question).toHaveValue('请帮我总结核心知识点，按重要程度分条列出。')
  await expect(page.locator('.messages article')).toHaveCount(0)
  await question.fill('概率的定义')
  await checkSendButton(page)
  await button('发送').click()
  await expect(page.locator('.answer-bubble p')).toContainText('依据不足')
  await expect(page.locator('.answer-bubble')).toHaveCSS('border-top-left-radius', '3px')
  await button('生成任务').click()
  await button('学习助手').click()
  await expect(page.locator('.messages article b')).toHaveText('概率的定义')
  await expect(shortcuts).toHaveCount(0)
  await button('新对话').click()
  await expect(question).toHaveValue('')
  await question.fill('另一个问题')
  await question.press('Enter')
  await expect(page.locator('main h1')).toHaveText('另一个问题')
  await expect(page.locator('.messages article')).toHaveCount(1)
  await button('对话记录').click()
  const list = page.locator('.thread-list')
  await expect(list.locator('button')).toHaveCount(2)
  const anchor = (await button('对话记录').boundingBox())!
  const panel = (await list.boundingBox())!
  expect(Math.abs(panel.x + panel.width - anchor.x - anchor.width)).toBeLessThan(1)
  expect(panel.y - anchor.y - anchor.height).toBeCloseTo(8, 0)
  await page.screenshot({ path: test.info().outputPath('assistant-history.png') })
  await question.click()
  await expect(list).toBeHidden()
  await button('对话记录').press('ArrowDown')
  await expect(list.locator('button').first()).toBeFocused()
  await page.keyboard.press('ArrowDown')
  await expect(list.locator('button').last()).toBeFocused()
  await page.keyboard.press('Escape')
  await expect(button('对话记录')).toBeFocused()
  await button('对话记录').click()
  await page.locator('.thread-list button').last().click()
  await page.reload()
  await expect(page.locator('.messages article b')).toHaveText('概率的定义')
  await button('学习首页').click()
  await expect(page.locator('main header h1')).toContainText('你好')
  await expect(button('问问学习助手')).toHaveCount(0)
  expect(errors).toEqual([])
})

test('profile popup, centered settings, keyboard and preserved work', async ({ page }) => {
  const { button, errors } = await setup(page)
  const menu = button('用户菜单')
  const popup = page.locator('#user-dropdown')
  const modal = page.getByRole('dialog', { name: '个人设置' })
  await expect(page.locator('.rail').getByText('个人设置')).toHaveCount(0)
  await page.getByRole('button', { name: /配置个人模型/ }).click()
  await expect(modal.getByRole('heading', { name: '模型配置' })).toBeVisible()
  await page.keyboard.press('Escape')
  await expect(modal).toHaveCount(0)
  await button('学习助手').click()
  const draft = page.getByPlaceholder('向学习助手提问…')
  await draft.fill('读到第三章')
  await menu.click()
  await expect(popup).toBeVisible()
  await expect(popup.locator('.menu-item').first()).toHaveCSS('outline-style', 'none')
  await expect(popup.locator('.menu-item')).toHaveText([
    '个人信息',
    '模型配置',
    '用量记录',
    '账号与安全',
    '退出登录',
  ])
  await page.locator('main h1').click()
  await expect(popup).toHaveCount(0)
  await menu.focus()
  await page.keyboard.press('Enter')
  await expect(button('个人信息')).toBeFocused()
  await expect(button('个人信息')).toHaveCSS('outline-style', 'solid')
  await expect(button('个人信息')).toHaveCSS('outline-color', 'rgb(80, 71, 218)')
  await page.keyboard.press('ArrowDown')
  await expect(button('模型配置')).toBeFocused()
  await page.keyboard.press('Escape')
  await expect(menu).toBeFocused()
  for (const section of ['个人信息', '模型配置', '用量记录', '账号与安全']) {
    await settings(page, section)
    await expect(popup).toHaveCount(0)
    await expect(modal.locator('[aria-current=page]')).toHaveText(
      section === '账号与安全' ? '个人信息' : section,
    )
    const box = await modal.boundingBox()
    expect(box).toEqual({ x: 43, y: 20, width: 1280, height: 820 })
    if (section === '个人信息') {
      await expect(modal.getByRole('heading', { name: section })).toBeVisible()
      const chooser = page.waitForEvent('filechooser')
      await modal.locator('.identity').getByRole('button', { name: '更换头像' }).click()
      await (
        await chooser
      ).setFiles({
        name: 'avatar.png',
        mimeType: 'image/png',
        buffer: await modal.locator('.identity').screenshot(),
      })
      await expect(modal.getByAltText('头像预览')).toBeVisible()
      await page.getByLabel('昵称').fill('小林')
      await button('保存个人信息').click()
      await expect(modal.getByText('个人信息已保存')).toBeVisible()
    }
    await button('关闭设置').click()
    await expect(menu).toBeFocused()
    await expect(draft).toHaveValue('读到第三章')
  }
  await button('学习首页').click()
  await expect(page.locator('.toast')).toHaveCount(0)
  await menu.click()
  await expect(popup).toContainText('小林')
  await page.screenshot({ path: test.info().outputPath('user-menu.png') })
  await button('模型配置').click()
  await page.screenshot({ path: test.info().outputPath('settings-models.png') })
  await modal.locator('.settings-content').click({ position: { x: 8, y: 8 } })
  await expect(modal).toBeVisible()
  await page.mouse.move(510, 380)
  await page.mouse.down()
  await page.mouse.move(10, 380, { steps: 6 })
  await page.mouse.up()
  await expect(modal).toBeVisible()
  await page.mouse.click(10, 380)
  await expect(modal).toHaveCount(0)
  await expect(menu).toBeFocused()
  await page.setViewportSize({ width: 1600, height: 1050 })
  await settings(page, '账号与安全')
  expect(await modal.boundingBox()).toEqual({ x: 160, y: 75, width: 1280, height: 900 })
  await page.mouse.click(1580, 400)
  await expect(modal).toHaveCount(0)
  await page.setViewportSize({ width: 390, height: 760 })
  await settings(page, '用量记录')
  await expect(modal).toBeVisible()
  expect(await modal.boundingBox()).toEqual({ x: 20, y: 20, width: 350, height: 720 })
  await page.mouse.click(180, 8)
  await expect(modal).toHaveCount(0)
  await settings(page, '个人信息')
  await page.mouse.click(180, 750)
  await expect(modal).toHaveCount(0)
  await expect(menu).toBeVisible()
  expect(errors).toEqual([])
})

test('provider catalog, keyboard, model picker, local verification and credential boundaries', async ({
  page,
}) => {
  const { button, errors } = await setup(page)
  const calls: string[] = []
  page.on('request', (req) => {
    if (req.url().includes('models/providers')) calls.push(req.url())
  })
  await settings(page, '模型配置')
  const trigger = page.locator('.provider-value')
  const search = page.getByRole('combobox', { name: '搜索服务商' })
  const address = page.getByPlaceholder('https://api.openai.com/v1')
  const id = page.getByPlaceholder('模型 ID')
  const key = page.getByLabel('API 密钥')
  await expect(trigger).toContainText('自定义')
  await trigger.click()
  await expect(search).toBeFocused()
  await expect(page.getByRole('option').first()).toHaveAttribute('aria-selected', 'true')
  await expect(page.getByRole('option').first().locator('img')).toHaveAttribute('src', /^data:image\/svg/)
  await page.mouse.move(1, 1)
  await page.screenshot({ path: test.info().outputPath('provider-menu.png') })
  await search.fill('NoSuchVendor')
  await expect(page.getByText('未找到匹配的服务商')).toBeVisible()
  await search.fill('DashScope')
  await search.press('Enter')
  await expect(trigger).toContainText('阿里云')
  await expect(address).toHaveValue('https://dashscope.aliyuncs.com/compatible-mode/v1')
  await id.click()
  await page.getByRole('option').filter({ hasText: 'qwen-plus' }).first().click()
  await expect(id).toHaveValue(/qwen-plus/)
  await id.fill('qwen-plus')
  await expect(page.getByRole('listbox', { name: '模型名称' }).getByRole('option').first()).toContainText(
    'qwen-plus',
  )
  await id.press('Escape')
  await id.fill('fixture')
  await key.fill('temporary-key')
  await address.fill('http://127.0.0.1:18096/v1')
  await expect(key).toHaveValue('')
  await key.fill('sample-key')
  await button('验证并启用').click()
  await expect(page.getByText('已启用', { exact: true })).toBeVisible()
  await expect(key).toHaveValue('')
  await expect(key).toHaveAttribute('placeholder', /留空保留/)
  await button('关闭设置').click()
  await settings(page, '模型配置')
  await expect(trigger).toContainText('阿里云')
  await expect(id).toHaveValue('fixture')
  await expect(address).toHaveValue('http://127.0.0.1:18096/v1')
  await key.fill('temporary-key')
  await trigger.click()
  await search.fill('deepseek')
  await page
    .getByRole('option')
    .filter({ hasText: /^DeepSeek/ })
    .first()
    .click()
  await expect(key).toHaveValue('')
  await expect(id).toHaveValue('')
  await expect(address).toHaveValue('https://api.deepseek.com/v1')
  await address.fill('http://127.0.0.1:18096/v1')
  await expect(key).not.toHaveAttribute('placeholder', /留空保留/)
  await button('撤销修改').click()
  await expect(trigger).toContainText('阿里云')
  await button('向量模型').click()
  await trigger.click()
  await expect(page.getByRole('option').filter({ hasText: /^DeepSeek/ })).toHaveCount(0)
  await search.press('Escape')
  await expect(page.getByRole('dialog', { name: '个人设置' })).toBeVisible()
  await expect(search).toHaveCount(0)
  await button('重排序').click()
  await trigger.click()
  await search.fill('阿里云')
  await search.press('Enter')
  await expect(address).toHaveValue(/services\/rerank/)
  await trigger.click()
  await search.fill('lkeap')
  await search.press('Enter')
  await expect(page.getByLabel(/SecretKey/)).toBeVisible()
  await expect(address).toHaveAttribute('readonly', '')
  await button('生成模型').click()
  await expect(trigger).toContainText('阿里云')
  await trigger.click()
  await search.fill('Azure')
  await search.press('Enter')
  await expect(address).toHaveValue('https://{resource}.openai.azure.com')
  await expect(page.getByText(/替换为你的资源名称/)).toBeVisible()
  expect(calls).toHaveLength(3)
  expect(errors).toEqual([])
})

test('provider catalog retries and fits a compact dialog', async ({ page }) => {
  const { button, errors } = await setup(page)
  await page.route(
    '**/models/providers?model_type=chat',
    (r) => r.fulfill({ status: 503, json: { error: 'offline' } }),
    { times: 1 },
  )
  await settings(page, '模型配置')
  await button('重新加载').click()
  await page.setViewportSize({ width: 760, height: 590 })
  const trigger = page.locator('.provider-value')
  await trigger.click()
  const menu = page.locator('.catalog-panel')
  await expect(menu).toBeVisible()
  const box = (await menu.boundingBox())!
  expect(box.y).toBeGreaterThan(19)
  expect(box.y + box.height).toBeLessThanOrEqual(570)
  await page.getByRole('heading', { name: '个人设置' }).click()
  await expect(menu).not.toBeVisible()
  await trigger.click()
  await page.getByRole('combobox', { name: '搜索服务商' }).fill('深度求索')
  await page.keyboard.press('Enter')
  await expect(menu).not.toBeVisible()
  await expect(page.getByLabel('API 密钥')).toBeVisible()
  await expect(page.getByPlaceholder('https://api.openai.com/v1')).toHaveValue(/deepseek/)
  expect(errors).toEqual([])
})

test('DeepSeek reports provider status, clears stale results and preserves the saved key', async ({
  page,
}) => {
  const { button, errors } = await setup(page)
  await settings(page, '模型配置')
  await page.locator('.provider-value').click()
  const search = page.getByRole('combobox', { name: '搜索服务商' })
  await search.fill('深度求索')
  await search.press('Enter')
  const address = page.getByPlaceholder('https://api.openai.com/v1')
  await expect(address).toHaveValue('https://api.deepseek.com/v1')
  await address.fill('http://127.0.0.1:18096/v1')
  const model = page.getByPlaceholder('模型 ID')
  await model.click()
  await page.getByRole('option').filter({ hasText: 'deepseek-flash' }).first().click()
  const key = page.getByLabel('API 密钥')
  const feedback = page.locator('.connection-result')
  await key.fill('incorrect')
  await button('测试连接').click()
  await expect(feedback).toContainText('认证失败（HTTP 401）')
  await expect(feedback).not.toContainText('private-fixture')
  await expect(key).toHaveValue('incorrect')
  await expect(button('测试连接')).toBeEnabled()
  await page.screenshot({ path: test.info().outputPath('model-check.png') })
  await key.fill('Bearer sample-key')
  await expect(feedback).toHaveCount(0)
  await button('测试连接').click()
  await expect(feedback).toContainText('连接测试通过')
  await expect(page.getByText('未启用', { exact: true })).toBeVisible()
  await button('验证并启用').click()
  await expect(page.getByText('已启用', { exact: true })).toBeVisible()
  await expect(key).toHaveValue('')
  await key.fill('forbidden')
  await button('验证并启用').click()
  await expect(feedback).toContainText('权限不足（HTTP 403）')
  await expect(feedback).not.toContainText('private-fixture')
  await key.fill('rate-limit')
  await button('测试连接').click()
  await expect(feedback).toContainText('HTTP 429')
  await button('用量记录').click()
  await expect(page.getByText(/权限不足（HTTP 403）/).first()).toBeVisible()
  await expect(page.getByText(/HTTP 429/).first()).toBeVisible()
  await expect(page.getByText(/private-fixture/)).toHaveCount(0)
  await button('模型配置').click()
  await expect(model).toHaveValue('deepseek-flash')
  await expect(key).toHaveValue('')
  await button('测试连接').click()
  await expect(feedback).toContainText('连接测试通过')
  expect(errors).toEqual([])
})

test('embedding settings leave existing documents alone and indexing runs on upload', async ({ page }) => {
  const { button, errors } = await setup(page)
  await button('学习资料').click()
  await button('创建资料库').click()
  await page.locator('dialog input').fill('模型切换测试')
  await button('确认').click()
  await button('打开资料库 模型切换测试').click()
  const upload = async (name: string, text: string) => {
    await page
      .locator('input[type=file]')
      .setInputFiles({ name, mimeType: 'text/plain', buffer: Buffer.from(text) })
    await expect(page.locator('.listItem').filter({ hasText: name }).locator('.badge')).toHaveText('已就绪', {
      timeout: 12000,
    })
  }
  const search = async (text: string, expected: string[]) => {
    await page.getByRole('searchbox', { name: '检索' }).fill(text)
    const result = page.waitForResponse(
      (r) => r.url().endsWith('/api/v1/search') && r.request().method() === 'POST',
    )
    await button('搜索').click()
    const refs = await (await result).json()
    expect(refs.map((r: { Name: string }) => r.Name).sort()).toEqual(expected)
    await expect(page.locator('.hit')).toHaveCount(expected.length)
    await page.getByRole('searchbox', { name: '检索' }).fill('')
  }
  const enable = async (model: string) => {
    await settings(page, '模型配置')
    await button('向量模型').click()
    await expect(page.getByText(/更改配置不会重建已有资料的索引/)).toBeVisible()
    await page.getByPlaceholder('https://api.openai.com/v1').fill('http://127.0.0.1:18096/v1')
    await page.getByPlaceholder('模型 ID').fill(model)
    await page.getByLabel('API 密钥').fill('sample-key')
    const request = page.waitForRequest((r) => r.url().endsWith('/api/v1/models') && r.method() === 'POST', {
      timeout: 5000,
    })
    await button('验证并启用').click()
    expect((await request).postDataJSON()).not.toHaveProperty('Confirm')
    await expect(page.getByText('已启用', { exact: true })).toBeVisible()
    await expect(page.getByRole('dialog')).toHaveCount(1)
    if (model === 'fixture-a')
      await page.screenshot({ path: test.info().outputPath('embedding-settings.png') })
    await button('关闭设置').click()
  }
  await upload('plain.txt', 'initial words')
  await enable('fixture-a')
  await search('absent', [])
  await upload('first.txt', 'apple')
  await search('absent', ['first.txt'])
  await enable('fixture-b')
  await search('apple', ['first.txt'])
  await upload('second.txt', 'banana')
  await search('absent', ['second.txt'])
  await search('initial', ['plain.txt', 'second.txt'])
  expect(errors).toEqual([])
})

test('library keeps the loading badge spinning through queue, parsing and indexing', async ({ page }) => {
  const { button, errors } = await setup(page)
  await button('学习资料').click()
  await button('创建资料库').click()
  await page.locator('dialog input').fill('自学笔记')
  await button('确认').click()
  await button('打开资料库 自学笔记').click()
  // Control short-lived phases while letting normal workspace polling update the row.
  let status = 'queued'
  await page.route('**/api/v1/workspace', async (route) => {
    const response = await route.fetch()
    const snapshot = await response.json()
    for (const doc of snapshot.Documents || []) doc.Status = status
    await route.fulfill({ response, json: snapshot })
  })
  await page.locator('input[type=file]').setInputFiles({
    name: '投资学读书笔记.md',
    mimeType: 'text/markdown',
    buffer: Buffer.from('# 学习笔记\n风险与收益'),
  })
  const row = page.locator('.docrow').filter({ hasText: '投资学读书笔记.md' })
  const badge = row.getByRole('status')
  const spinner = badge.locator('.document-spinner')
  const rotation = () => spinner.evaluate((el) => getComputedStyle(el).transform)
  let previous
  for (const [state, text] of [
    ['queued', '排队中'],
    ['parsing', '解析中'],
    ['indexing', '建立索引中'],
  ]) {
    status = state
    await expect(badge).toHaveText(text)
    await expect(spinner).toBeVisible()
    await expect(spinner).toHaveAttribute('aria-hidden', 'true')
    await expect(button('取消处理')).toBeEnabled()
    await page.getByRole('combobox', { name: '处理状态' }).click()
    await expect(page.getByRole('option', { name: text, exact: true })).toBeVisible()
    await page.keyboard.press('Escape')
    const initial = await rotation()
    await expect.poll(rotation).not.toBe(initial)
    // A new start time would indicate that a status update restarted the animation.
    const current = {
      bounds: await badge.boundingBox(),
      started: await spinner.evaluate((el) => el.getAnimations()[0].startTime),
    }
    if (previous) expect(current).toEqual(previous)
    previous = current
  }
  await row.screenshot({ path: test.info().outputPath('indexing-row.png') })
  await page.emulateMedia({ reducedMotion: 'reduce' })
  await expect(spinner).toHaveCSS('animation-name', 'none')
  await page.emulateMedia({ reducedMotion: 'no-preference' })
  for (const [state, text] of [
    ['failed', '处理失败'],
    ['canceled', '已取消'],
    ['ready', '已就绪'],
  ]) {
    status = state
    if (state !== 'failed') await page.reload()
    await expect(badge).toHaveText(text)
    await expect(spinner).toHaveCount(0)
    await expect(button('取消处理')).toHaveCount(0)
  }
  await page.locator('.docrow .more').click()
  await expect(page.getByRole('menuitem')).toHaveText(['预览', '练习', '编辑', '删除'])
  expect(errors).toEqual([])
})

test('keep working through a slow save, lost acknowledgment and rapid answer edits', async ({ page }) => {
  const { button, errors } = await setup(page)
  await settings(page, '模型配置')
  await page.getByPlaceholder('https://api.openai.com/v1').fill('http://127.0.0.1:18096/v1')
  await page.getByPlaceholder('模型 ID').fill('fixture')
  await button('验证并启用').click()
  await expect(page.getByText('已启用', { exact: true })).toBeVisible()
  await button('关闭设置').click()
  await button('学习资料').click()
  await button('创建资料库').click()
  await page.locator('dialog input').fill('答题保存测试')
  await button('确认').click()
  await button('打开资料库 答题保存测试').click()
  await page.locator('input[type=file]').setInputFiles({
    name: '统计.md',
    mimeType: 'text/markdown',
    buffer: Buffer.from('# 条件概率\n事件\n条件概率等于联合概率除以条件的概率。\n独立性'),
  })
  await expect(button('创建课程')).toBeVisible()
  const ready = (await page.locator('.document-status').boundingBox())!
  const create = (await button('创建课程').boundingBox())!
  expect(create.height).toBe(ready.height)
  expect(create.y).toBe(ready.y)
  await button('更多操作 统计.md').click()
  await page.getByRole('menuitem', { name: '练习' }).click()
  await button('生成练习').click()
  await expect(button('交卷')).toBeVisible()
  const questions = page.locator('article.card').filter({ has: page.locator('.choice') })
  await expect(questions).toHaveCount(5)
  const single = questions.filter({ has: page.locator('input[type=radio]') }).first()
  const multiple = questions.filter({ has: page.locator('input[type=checkbox]') }).first()
  const answers = () => page.locator('.choice.picked').allTextContents()
  const sync = page.locator('.dock')
  let release!: () => void
  const hold = new Promise<void>((resolve) => {
    release = resolve
  })
  let writes = 0
  await page.route('**/api/v1/papers/answer', async (route) => {
    const n = ++writes
    if (n === 1) await hold
    if (n === 3) {
      const result = await route.fetch()
      expect(result.status()).toBe(200)
      await route.abort()
      return
    }
    await route.continue()
  })
  await questions.first().locator('.choice').first().click()
  try {
    await expect(sync).toContainText('保存中')
    await expect(button('交卷')).toBeDisabled()
    await expect(page.locator('.choice input:disabled')).toHaveCount(0)
    for (let i = 1; i < 5; i++) await questions.nth(i).locator('.choice').first().click()
    await single.locator('.choice').nth(1).click()
    await multiple.locator('.choice').nth(1).click()
    await multiple.locator('.choice').first().click()
    await expect(sync).toContainText('剩余 0 题')
    await expect(page.locator('.choice.picked')).toHaveCount(5)
    const selected = await answers()
    await page.locator('aside.rail').getByRole('button', { name: '测验记录' }).click()
    await button('打开').first().click()
    await expect(sync).toContainText('保存中')
    expect(await answers()).toEqual(selected)
    expect(writes).toBe(1)
    await page.screenshot({ path: test.info().outputPath('answer-saving.png') })
  } finally {
    release()
  }
  await expect(sync).toContainText('已同步')
  expect(writes).toBe(2)
  await expect(single.locator('input').nth(1)).toBeChecked()
  await expect(multiple.locator('input').first()).not.toBeChecked()
  await expect(multiple.locator('input').nth(1)).toBeChecked()
  await single.locator('.choice').first().click()
  await expect(button('重试保存')).toBeVisible()
  await expect(button('交卷')).toHaveCount(0)
  await multiple.locator('.choice').first().click()
  const finalAnswers = await answers()
  expect(finalAnswers).toHaveLength(6)
  await button('重试保存').click()
  await expect(sync).toContainText('已同步')
  expect(writes).toBe(4)
  await page.reload()
  await expect(sync).toContainText('剩余 0 题')
  expect(await answers()).toEqual(finalAnswers)
  await button('交卷').click()
  await button('确认').click()
  await expect(page.getByText(/练习不计入任务进度/)).toBeVisible()
  await expect(page.locator('.choice input:enabled')).toHaveCount(0)
  expect(errors).toEqual([])
})

test('library selects, combined filters, keyboard controls and responsive menus', async ({ page }) => {
  const { button, errors } = await setup(page)
  const combo = (name: string) => page.getByRole('combobox', { name, exact: true })
  const option = (name: string) => page.getByRole('option', { name, exact: true })
  const rows = page.locator('.docrow')
  const list = page.getByRole('listbox')
  await settings(page, '个人信息')
  await page.getByLabel('昵称').fill('小林')
  await button('保存个人信息').click()
  await expect(page.locator('.settings-modal-shell').getByText('个人信息已保存')).toBeVisible()
  await button('关闭设置').click()
  await button('学习资料').click()
  const longName = '自学资料与课后练习'.repeat(5)
  for (const name of [longName, '概率论与数理统计']) {
    await button('创建资料库').click()
    await page.locator('dialog input').fill(name)
    await button('确认').click()
    await expect(button('打开资料库 ' + name)).toBeVisible()
  }
  await button('打开资料库 概率论与数理统计').click()
  await expect(combo('选择资料库')).toHaveText('概率论与数理统计')
  const doc = await page.context().newPage()
  await doc.setContent('<h1>Probability</h1><p>Conditional probability and independence</p>')
  const pdf = await doc.pdf()
  await doc.close()
  await page.locator('input[type=file]').setInputFiles([
    { name: '随机变量与分布.pdf', mimeType: 'application/pdf', buffer: pdf },
    {
      name: '条件概率与独立性.md',
      mimeType: 'text/markdown',
      buffer: Buffer.from('# 条件概率与独立性\n条件概率等于联合概率除以条件的概率。'.repeat(40)),
    },
    {
      name: '第一章 课后习题.txt',
      mimeType: 'text/plain',
      buffer: Buffer.from('条件概率与独立性的区别'.repeat(24)),
    },
    {
      name: '贝叶斯公式学习笔记.md',
      mimeType: 'text/markdown',
      buffer: Buffer.from('# 贝叶斯公式\n先验概率与后验概率'.repeat(50)),
    },
  ])
  await expect(page.locator('.docrow .course-action')).toHaveCount(4, { timeout: 15000 })
  const note = rows.filter({ hasText: '贝叶斯公式学习笔记' })
  await note.locator('.more').click()
  await note.getByRole('menuitem', { name: '编辑' }).click()
  await page.getByRole('dialog').getByLabel('文件夹').fill('课堂笔记')
  await button('保存').click()
  await expect(note).toContainText('课堂笔记')
  const more = note.locator('.more')
  await more.press('Enter')
  await expect(note.getByRole('menuitem', { name: '预览' })).toBeFocused()
  await page.keyboard.press('ArrowUp')
  await expect(note.getByRole('menuitem', { name: '删除' })).toBeFocused()
  await page.keyboard.press('Escape')
  await expect(more).toBeFocused()
  await more.click()
  await note.getByRole('menuitem', { name: '删除' }).click()
  await button('取消').click()
  await expect(note).toBeVisible()
  const fav = note.getByRole('button', { name: '切换收藏' })
  await fav.click()
  await expect(fav).toHaveAttribute('aria-pressed', 'true')
  await page.mouse.move(0, 0)
  const filters = page.getByRole('search')
  await expect(page.locator('.toast')).toHaveCount(0)
  const heights = await filters
    .locator('button, input')
    .evaluateAll((items) => items.map((item) => item.getBoundingClientRect().height))
  expect(heights).toEqual([40, 40, 40, 40, 40, 40])
  await page.screenshot({ path: test.info().outputPath('library.png'), animations: 'disabled' })
  await combo('处理状态').click()
  await expect(option('全部状态')).toHaveAttribute('aria-selected', 'true')
  await expect(list).toBeInViewport({ ratio: 1 })
  await page.screenshot({ path: test.info().outputPath('library-menu.png'), animations: 'disabled' })
  await page.keyboard.press('End')
  await page.keyboard.press('Escape')
  await expect(list).toHaveCount(0)
  await expect(combo('处理状态')).toBeFocused()
  await expect(combo('处理状态')).toHaveCSS('box-shadow', 'none')
  await expect(combo('处理状态')).toHaveText('状态')
  await combo('格式').press('Enter')
  await page.keyboard.press('m')
  await page.keyboard.press('Enter')
  await expect(combo('格式')).toHaveText('MD')
  await expect(combo('格式')).toHaveCSS('color', 'rgb(80, 71, 218)')
  await expect(rows).toHaveCount(2)
  await combo('格式').click()
  await expect(option('MD')).toHaveAttribute('aria-selected', 'true')
  await combo('文件夹').click()
  await expect(page.getByRole('listbox', { name: '格式' })).toHaveCount(0)
  await option('课堂笔记').click()
  await expect(rows).toHaveCount(1)
  await combo('处理状态').click()
  await option('已就绪').click()
  await button('收藏').click()
  await expect(note).toBeVisible()
  await combo('格式').click()
  await option('PDF').click()
  await expect(page.getByText('没有匹配的资料')).toBeVisible()
  await button('清除筛选').click()
  await expect(rows).toHaveCount(4)
  await combo('文件夹').press('Space')
  await page.keyboard.press('Tab')
  await expect(combo('格式')).toBeFocused()
  await expect(list).toHaveCount(0)
  await combo('格式').click()
  await page.getByRole('heading', { name: '文档列表' }).click()
  await expect(list).toHaveCount(0)
  await note.locator('.more').click()
  await note.getByRole('menuitem', { name: '练习' }).click()
  const modal = page.getByRole('dialog')
  await expect(modal).toBeVisible()
  await combo('难度').click()
  await expect(modal.getByRole('listbox')).toBeVisible()
  await page.keyboard.press('Escape')
  await expect(modal).toBeVisible()
  await combo('难度').press('Enter')
  await page.keyboard.press('ArrowDown')
  await page.keyboard.press('Enter')
  await expect(combo('难度')).toHaveText('进阶')
  await page.mouse.move(0, 0)
  await page.screenshot({ path: test.info().outputPath('practice.png'), animations: 'disabled' })
  await button('关闭').click()
  for (const width of [1440, 1024, 768, 375]) {
    await page.setViewportSize({ width, height: 800 })
    await combo('处理状态').click()
    await expect(list).toBeInViewport({ ratio: 1 })
    expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBe(width)
    await page.screenshot({
      path: test.info().outputPath('library-' + width + '.png'),
      animations: 'disabled',
    })
    await page.keyboard.press('Escape')
    await combo('选择资料库').click()
    await expect(list).toBeInViewport({ ratio: 1 })
    await option(longName).click()
    await expect(rows).toHaveCount(0)
    await expect(combo('选择资料库')).toHaveText(longName)
    expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBe(width)
    await combo('选择资料库').click()
    await option('概率论与数理统计').click()
    await expect(rows).toHaveCount(4)
  }
  expect(errors).toEqual([])
})

test('model extra options stay inside the settings dialog', async ({ page }) => {
  const { button, errors } = await setup(page)
  await settings(page, '模型配置')
  await button('重排序').click()
  const scale = page.getByRole('combobox', { name: 'Rerank 分数标度' })
  await expect(scale).toHaveText('使用默认值')
  await scale.click()
  const menu = page.getByRole('dialog').getByRole('listbox')
  await expect(menu).toBeInViewport({ ratio: 1 })
  await menu.getByRole('option', { name: /已归一化/ }).click()
  await expect(scale).toContainText('已归一化')
  await scale.press('Home')
  await page.keyboard.press('Enter')
  await expect(scale).toHaveText('使用默认值')
  await button('关闭设置').click()
  expect(errors).toEqual([])
})

test('long menus, plan and assistant scope, dependent chapter and concept choices', async ({ page }) => {
  const { button, errors } = await setup(page)
  // Supply enough chapters to exceed the height of the menu even on a large display.
  await page.route('**/api/v1/workspace', async (route) => {
    const response = await route.fetch()
    const w = await response.json()
    w.Libraries = [
      { ID: 'library', Name: '数学' },
      { ID: 'physics', Name: '物理' },
    ]
    w.Documents = Array.from({ length: 24 }, (_, i) => ({
      ID: 'file' + i,
      Name: '教材 ' + (i + 1) + '.md',
      LibraryID: i === 23 ? 'physics' : 'library',
      Status: 'ready',
      Version: 1,
    }))
    w.Courses = ['概率入门', '统计学'].map((Title, i) => ({
      ID: 'course' + i,
      Title,
      DocumentID: 'file' + i,
      Published: true,
      Chapters: Array.from({ length: 30 }, (_, n) => ({
        Title: Title + ' · 第 ' + (n + 1) + ' 章',
        Minutes: 10,
        Concepts: [{ Name: '知识点 ' + (n + 1), ID: 'concept' + i + '-' + n }],
      })),
    }))
    w.Plans = w.Courses.map((c: any, i: number) => ({
      Title: c.Title,
      CourseID: c.ID,
      ID: 'plan' + i,
      Timezone: 'UTC',
      Minutes: 20,
    }))
    w.Tasks = w.Plans.map((p: any, i: number) => ({
      ID: 'task' + i,
      PlanID: p.ID,
      CourseID: p.CourseID,
      Chapter: 0,
      Status: 'new',
      Concepts: [],
      Date: '2020-01-01',
      Minutes: 10,
    }))
    await route.fulfill({ response, json: w })
  })
  await page.reload()
  const combo = (name: string) => page.getByRole('combobox', { name, exact: true })
  const option = (name: string) => page.getByRole('option', { name, exact: true })
  await checkHomeAlignment(page)
  const filterBox = (await combo('学习计划').boundingBox())!
  const firstTaskBox = (await page.locator('.task-row').first().boundingBox())!
  expect(firstTaskBox.y - filterBox.y - filterBox.height).toBeCloseTo(12)
  await combo('学习计划').click()
  await option('统计学 · 20 分钟 / 天').click()
  await expect(page.locator('.listItem')).toHaveCount(1)
  await expect(page.locator('.listItem')).toContainText('统计学')
  await button('全部任务').click()
  await expect(page.locator('.listItem')).toHaveCount(2)
  await combo('课程').click()
  await option('统计学').click()
  await expect(page.locator('.listItem')).toContainText('统计学')
  await combo('任务状态').click()
  await option('已完成').click()
  await expect(page.getByText('没有符合筛选条件的任务')).toBeVisible()
  await button('清除筛选').click()
  await expect(page.locator('.listItem')).toHaveCount(2)
  await button('返回学习首页').click()
  await button('查看计划 统计学').press('Enter')
  await expect(page.locator('.summary')).toContainText('统计学')
  await button('返回学习首页').click()
  await page
    .locator('.plan-card')
    .filter({ hasText: '统计学' })
    .click({ position: { x: 12, y: 12 } })
  await expect(page.locator('h1')).toHaveText('计划详情')
  const backBox = (await button('返回学习首页').boundingBox())!
  const summaryBox = (await page.locator('.summary').boundingBox())!
  expect(Math.abs(backBox.x + backBox.width - summaryBox.x - summaryBox.width)).toBeLessThan(1)
  expect(backBox.y + backBox.height).toBeLessThanOrEqual(summaryBox.y)
  await expect(page.locator('.summary')).toContainText('20 分钟')
  await expect(page.locator('.group')).toContainText('统计学')
  await expect(page.locator('.listItem')).toHaveCount(1)
  await button('返回学习首页').click()
  await button('学习助手').click()
  const plus = button('添加')
  const add = page.getByRole('menuitem', { name: '添加资料' })
  await expect(combo('检索范围')).toHaveCount(0)
  await plus.press('ArrowDown')
  await expect(add).toBeFocused()
  await page.keyboard.press('Escape')
  await expect(plus).toBeFocused()
  await plus.click()
  await add.click()
  const search = page.locator('.picker input[type=search]')
  await expect(search).toBeFocused()
  await expect(button('确定')).toBeDisabled()
  await expect(page.locator('.picker input[type=checkbox]')).toHaveCount(0)
  await page.screenshot({ path: test.info().outputPath('assistant-picker.png') })
  await search.fill('数学')
  await expect(button('打开资料库 物理')).toHaveCount(0)
  await button('打开资料库 数学').press('Enter')
  await expect(search).toBeFocused()
  await expect(page.getByRole('checkbox', { name: '教材 24.md v1' })).toHaveCount(0)
  await page.getByRole('checkbox', { name: '教材 1.md v1' }).check()
  await page.screenshot({ path: test.info().outputPath('assistant-documents.png') })
  await button('全部资料库').click()
  await button('打开资料库 物理').click()
  await search.fill('24.md')
  await page.getByRole('checkbox', { name: '教材 24.md v1' }).check()
  await expect(page.getByText('已选择 2 份文档')).toBeVisible()
  await button('确定').click()
  await expect(page.getByPlaceholder('向学习助手提问…')).toBeFocused()
  await page.screenshot({ path: test.info().outputPath('assistant-files.png') })
  await plus.click()
  await add.click()
  await button('打开资料库 数学').click()
  await page.getByRole('checkbox', { name: '教材 1.md v1' }).uncheck()
  await page.keyboard.press('Escape')
  await expect(plus).toBeFocused()
  await button('移除 教材 1.md v1').click()
  await button('移除 教材 24.md v1').press('Enter')
  await expect(page.locator('.attachments')).toHaveCount(0)
  await plus.click()
  await add.click()
  await page.getByRole('radio', { name: '选择整库 数学' }).check()
  await button('打开资料库 物理').click()
  await page.getByRole('checkbox', { name: '教材 24.md v1' }).check()
  await expect(page.getByText('已选择 1 份文档')).toBeVisible()
  await button('全部资料库').click()
  await page.getByRole('radio', { name: '选择整库 数学' }).press('Space')
  await expect(page.getByText('已选整库 · 数学')).toBeVisible()
  await button('确定').click()
  await button('移除 库 · 数学').click()
  await expect(button('学习工具')).toHaveCount(0)
  await expect(page.getByPlaceholder('向学习助手提问…')).toBeVisible()
  await button('我的课程').click()
  await page.locator('.course-footer .more').first().click()
  await page.getByRole('menuitem', { name: '章节练习' }).click()
  await combo('知识点').click()
  await option('知识点 1').click()
  await combo('章节').press('End')
  const last = option('统计学 · 第 30 章')
  await expect(last).toBeInViewport()
  await page.keyboard.press('Enter')
  await expect(combo('知识点')).toHaveText('本章全部')
  await combo('章节').click()
  await expect(last).toBeInViewport()
  await expect(last).toHaveAttribute('aria-selected', 'true')
  await page.keyboard.press('Escape')
  await combo('知识点').click()
  await option('知识点 30').click()
  await expect(combo('知识点')).toHaveText('知识点 30')
  await expect(button('生成练习')).toBeEnabled()
  expect(errors).toEqual([])
})

test('sidebar follows the divider, folds into icons and restores the saved width', async ({ page }) => {
  const { button, errors } = await setup(page)
  const rail = page.locator('aside.rail')
  const handle = page.getByRole('separator', { name: '调整侧边栏宽度' })
  const body = page.locator('main.body')
  async function layout(width: number) {
    await expect(handle).toHaveAttribute('aria-valuenow', String(width))
    await expect(rail).toHaveCSS('width', width + 'px')
    const right = await body.boundingBox()
    expect(right!.x).toEqual(width)
    expect(right!.width).toEqual(page.viewportSize()!.width - width)
  }
  async function drag(to: number, expected: number) {
    const edge = (await rail.boundingBox())!.width
    await page.mouse.move(edge, 300)
    await page.mouse.down()
    await page.mouse.move(to, 360, { steps: 12 })
    await expect(handle).toHaveClass(/is-dragging/)
    await layout(expected)
    await page.mouse.up()
    await expect(handle).not.toHaveClass(/is-dragging/)
    expect(await page.evaluate(() => document.body.style.userSelect)).toBe('')
    expect(await page.evaluate(() => document.body.style.cursor)).toBe('')
  }
  await layout(260)
  await page.setViewportSize({ width: 1920, height: 1080 })
  await layout(260)
  await drag(150, 48)
  await button('展开侧边栏').click()
  await layout(260)
  await page.setViewportSize({ width: 1366, height: 860 })
  await expect(handle).toHaveAttribute('aria-orientation', 'vertical')
  await drag(490, 280)
  await drag(180, 220)
  await drag(197, 220)
  await expect(rail.locator('.brand')).toBeVisible()
  await page.screenshot({ path: test.info().outputPath('sidebar-min.png'), animations: 'disabled' })
  await drag(253, 253)
  await page.reload()
  await layout(253)
  await button('学习助手').click()
  const draft = page.getByPlaceholder('向学习助手提问…')
  await draft.fill('先保留这段草稿')
  await drag(179, 48)
  await expect(draft).toHaveValue('先保留这段草稿')
  await expect(rail.locator('.brand')).toHaveCount(0)
  await expect(rail.locator('.user-info')).toBeHidden()
  await expect(rail.locator('.user-avatar')).toBeVisible()
  await expect(rail.locator('.nav-item')).toHaveCount(7)
  await button('学习资料').hover()
  await expect(button('学习资料').locator('.nav-label')).toHaveCSS('opacity', '1')
  await expect(button('学习资料').locator('.nav-label')).toBeInViewport({ ratio: 1 })
  await settings(page, '个人信息')
  await button('关闭设置').click()
  await expect(button('用户菜单')).toBeFocused()
  await expect(draft).toHaveValue('先保留这段草稿')
  await button('展开侧边栏').click()
  await layout(253)
  await button('收起侧边栏').click()
  await layout(48)
  await page.reload()
  await layout(48)
  await button('学习资料').click()
  await expect(page.getByRole('heading', { name: '个人资料库' })).toBeVisible()
  await expect(button('学习资料')).toHaveAttribute('aria-current', 'page')
  await button('展开侧边栏').click()
  await layout(253)
  await drag(150, 48)
  await drag(240, 240)
  await handle.press('ArrowLeft')
  await layout(220)
  await handle.press('ArrowLeft')
  await layout(48)
  await handle.press('ArrowRight')
  await layout(220)
  await handle.press('End')
  await layout(280)
  await handle.press('Home')
  await layout(48)
  await handle.press('ArrowRight')
  await layout(280)
  expect(errors).toEqual([])
})

test('sidebar keeps navigation usable in short and narrow windows', async ({ page }) => {
  const { button, errors } = await setup(page)
  const rail = page.locator('aside.rail')
  const handle = page.getByRole('separator', { name: '调整侧边栏宽度' })
  await page.emulateMedia({ reducedMotion: 'reduce' })
  await handle.press('End')
  await expect(rail).toHaveCSS('width', '280px')
  await page.setViewportSize({ width: 940, height: 420 })
  await expect(button('用户菜单')).toBeInViewport()
  await button('生成任务').click()
  await expect(page.locator('main h1')).toHaveText('生成任务')
  await button('学习首页').click()
  for (const width of [940, 768, 651]) {
    await page.setViewportSize({ width, height: 680 })
    await expect(rail).toHaveCSS('width', '280px')
    expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBe(width)
    await expect(button('用户菜单')).toBeInViewport({ ratio: 1 })
    await page.screenshot({ path: test.info().outputPath('sidebar-' + width + '.png') })
  }
  await button('收起侧边栏').click()
  await expect(rail).toHaveCSS('width', '48px')
  await page.setViewportSize({ width: 375, height: 800 })
  await expect(handle).toBeHidden()
  await expect(rail).toHaveCSS('width', '375px')
  await expect(button('展开侧边栏')).toBeHidden()
  await expect(button('学习资料').locator('.nav-label')).toHaveCSS('opacity', '1')
  await button('生成任务').click()
  await expect(page.locator('main h1')).toHaveText('生成任务')
  await expect(button('用户菜单')).toBeInViewport()
  await page.setViewportSize({ width: 1200, height: 780 })
  await expect(rail).toHaveCSS('width', '48px')
  await button('展开侧边栏').click()
  await expect(rail).toHaveCSS('width', '280px')
  await page.mouse.move(280, 360)
  await page.mouse.down()
  await page.mouse.move(229, 360)
  await page.evaluate(() => window.dispatchEvent(new Event('blur')))
  await expect(handle).not.toHaveClass(/is-dragging/)
  await page.mouse.up()
  await expect(rail).toHaveCSS('width', '229px')
  await page.evaluate(() => localStorage.setItem('learnmind_sidebar_width', 'NaN'))
  await page.reload()
  await expect(rail).toHaveCSS('width', '260px')
  expect(errors).toEqual([])
})

test('home task typography, inline status and aligned row arrows', async ({ page }) => {
  const { button, errors } = await setup(page)
  const title = '第1章 从费用、评级和基金经理入手挑选基金'
  await page.route('**/api/v1/workspace', async (route) => {
    const response = await route.fetch()
    const w = await response.json()
    w.Profile.Nickname = '小林'
    const zone = 'Asia/Shanghai'
    const date = new Date().toLocaleDateString('sv-SE', { timeZone: zone })
    w.Documents = [{ ID: 'doc', Status: 'ready' }]
    w.Courses = [
      { ID: 'course', DocumentID: 'doc', Title: '基金投资入门与实战技巧', Chapters: [{ Title: title }] },
    ]
    w.Plans = [{ ID: 'plan', Title: '基金投资入门与实战技巧', Minutes: 28, Timezone: zone }]
    w.Tasks = [
      {
        ID: 'task',
        PlanID: 'plan',
        CourseID: 'course',
        Chapter: 0,
        Status: 'learning',
        Date: date,
        Minutes: 28,
        Concepts: ['a', 'b', 'c', 'd'],
      },
    ]
    await route.fulfill({ response, json: w })
  })
  await page.reload()
  const heading = page.locator('.hero h2')
  const badge = page.locator('.task-meta .badge').first()
  const concepts = page.getByText('4 个知识点', { exact: true })
  await expect(heading).toHaveText(title)
  await expect(button('进入学习').locator('svg.lucide-chevron-right')).toHaveCount(1)
  await expect(badge).toHaveText('学习中')
  await expect(button('继续学习')).toHaveCount(0)
  for (const width of [1372, 1152, 1024, 940, 768, 651, 375, 320]) {
    await page.setViewportSize({ width, height: 850 })
    const start = (await page.locator('.task-arrow').first().boundingBox())!
    const resume = (await page.locator('.recent .task-arrow').boundingBox())!
    expect([start.x, start.width, start.height]).toEqual([resume.x, resume.width, resume.height])
    const count = (await concepts.boundingBox())!
    const tag = (await badge.boundingBox())!
    expect(tag.y >= count.y + count.height || tag.x > count.x + count.width).toBeTruthy()
    expect(tag.height).toBe(count.height)
    expect(tag.x + tag.width).toBeLessThan(start.x)
    const titleBox = (await heading.boundingBox())!
    const art = (await page.locator('.hero .scene').boundingBox())!
    expect(titleBox.x + titleBox.width <= art.x || titleBox.y + titleBox.height <= art.y).toBeTruthy()
    expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBe(width)
    if (width === 1372) {
      expect(titleBox.height).toBeLessThan(36)
      await page
        .locator('main.body')
        .screenshot({ path: test.info().outputPath('home-task-cards.png'), animations: 'disabled' })
    }
    if ([1152, 940, 651, 375, 320].includes(width))
      await page.screenshot({
        path: test.info().outputPath('task-cards-' + width + '.png'),
        animations: 'disabled',
      })
  }
  expect(errors).toEqual([])
})

test('library overview creates and filters cards and opens only the selected collection', async ({
  page,
}) => {
  const { button, errors } = await setup(page)
  await button('学习资料').click()
  const tile = (name: string) => button('打开资料库 ' + name)
  const cards = page.locator('.library-tile')
  const search = page.getByRole('searchbox', { name: '搜索资料库' })
  const path = page.getByRole('navigation', { name: '资料库路径' })
  const picker = path.getByRole('combobox', { name: '选择资料库' })
  async function expectLibraryPath(name: string) {
    await expect(picker).toHaveText(name)
    await expect(picker).toHaveAttribute('aria-current', 'page')
    await expect(path.locator(':scope > svg')).toHaveCount(1)
    await expect(path.getByText('文档', { exact: true })).toHaveCount(0)
    await expect(page.getByRole('heading', { name: '文档列表' })).toBeVisible()
  }
  await expect(page.getByText('把教材放在一起')).toBeVisible()
  await expect(button('上传资料')).toHaveCount(0)
  for (const [name, description] of [
    ['数据结构与算法', ''],
    ['概率论与数理统计', '课堂讲义、习题和期末复习笔记'],
    ['基金投资入门', '基金费用、评级和投资策略'],
  ]) {
    await button('创建资料库').click()
    await page.getByLabel('资料库名称').fill(name)
    await page.getByLabel(/资料库描述/).fill(description)
    await button('确认').click()
    await expect(tile(name)).toContainText('0 个文档')
    await expect(tile(name)).toContainText(description || '暂无描述')
  }
  await expect(cards).toHaveCount(3)
  await tile('概率论与数理统计').press('Enter')
  await expectLibraryPath('概率论与数理统计')
  await expect(button('上传资料')).toBeVisible()
  await page.locator('input[type=file]').setInputFiles([
    {
      name: '第一章 随机事件.md',
      mimeType: 'text/markdown',
      buffer: Buffer.from('# 随机事件\n样本空间与概率'),
    },
    { name: '课堂习题.txt', mimeType: 'text/plain', buffer: Buffer.from('条件概率与独立性') },
  ])
  await expect(page.locator('.docrow .course-action')).toHaveCount(2)
  await page.reload()
  await expectLibraryPath('概率论与数理统计')
  await picker.click()
  await page.getByRole('option', { name: '数据结构与算法' }).click()
  await expectLibraryPath('数据结构与算法')
  await expect(page.locator('.docrow')).toHaveCount(0)
  await picker.click()
  await page.getByRole('option', { name: '概率论与数理统计' }).click()
  await expectLibraryPath('概率论与数理统计')
  await expect(page.locator('.docrow .course-action')).toHaveCount(2)
  await button('返回资料库列表').click()
  await expect(tile('概率论与数理统计')).toContainText('2 个文档')
  await expect(cards.first()).toContainText('概率论与数理统计')
  await page.mouse.move(2, 2)
  await page.screenshot({ path: test.info().outputPath('library-list.png'), animations: 'disabled' })
  await page.reload()
  await search.fill('复习笔记')
  await expect(cards).toHaveCount(1)
  await expect(cards).toContainText('概率论与数理统计')
  await search.fill('不存在的关键词')
  await expect(cards).toHaveCount(0)
  await button('清除搜索').click()
  await page.getByRole('combobox', { name: '资料库排序' }).click()
  await page.getByRole('option', { name: '文档最多' }).click()
  await expect(cards.first()).toContainText('概率论与数理统计')
  await tile('基金投资入门').click()
  await expect(page.locator('.docrow')).toHaveCount(0)
  await expect(button('编辑资料库')).toHaveCount(0)
  await expect(button('删除库')).toHaveCount(0)
  await button('返回资料库列表').click()
  const more = button('更多操作 基金投资入门')
  const edit = page.getByRole('menuitem', { name: '编辑资料库' })
  const remove = page.getByRole('menuitem', { name: '删除库' })
  await more.press('Enter')
  await expect(edit).toBeFocused()
  await page.keyboard.press('ArrowDown')
  await expect(remove).toBeFocused()
  await page.keyboard.press('Escape')
  await expect(more).toBeFocused()
  await more.click()
  await search.click()
  await expect(edit).toHaveCount(0)
  await more.click()
  await edit.click()
  await page.getByLabel('资料库名称').fill('投资学')
  await page.getByLabel(/资料库描述/).fill('新的资料库说明')
  await button('确认').click()
  await expect(tile('投资学')).toBeVisible()
  await page.reload()
  await expect(tile('投资学')).toContainText('新的资料库说明')
  for (const width of [1024, 768, 651, 375, 320]) {
    await page.setViewportSize({ width, height: 800 })
    await expect(cards).toHaveCount(3)
    expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBe(width)
    if (width === 375) await page.screenshot({ path: test.info().outputPath('library-list-small.png') })
  }
  await tile('投资学').click()
  await expectLibraryPath('投资学')
  await button('返回资料库列表').click()
  await button('更多操作 投资学').click()
  await remove.click()
  await expect(page.getByRole('dialog')).toContainText('投资学')
  await expect(button('取消')).toBeFocused()
  await page.keyboard.press('Escape')
  await expect(button('更多操作 投资学')).toBeFocused()
  await button('更多操作 投资学').click()
  await remove.click()
  await button('确认删除').click()
  await expect(cards).toHaveCount(2)
  await expect(tile('概率论与数理统计')).toContainText('2 个文档')
  expect(errors).toEqual([])
})

test('personal token budget is saved separately and governs model requests', async ({ page }) => {
  const { button, errors } = await setup(page)
  const modal = page.getByRole('dialog', { name: '个人设置' })
  const budget = modal.getByRole('spinbutton', { name: '个人 Token 预算' })
  const save = button('保存预算')
  await settings(page, '个人信息')
  await expect(modal.getByText(/Token 预算/)).toHaveCount(0)
  const nickname = modal.getByLabel('昵称')
  await nickname.fill('未保存的昵称')
  await button('用量记录').click()
  await expect(budget).toHaveValue('0')
  await expect(budget).toHaveAccessibleDescription(/所有模型.*不按月重置.*达到上限.*填 0 表示不限/)
  await expect(save).toBeDisabled()
  for (const value of ['', '-1', '1.5', '9007199254740992']) {
    await budget.fill(value)
    await expect(save).toBeDisabled()
    await expect(budget).toHaveAttribute('aria-invalid', 'true')
  }
  await budget.fill('1500')
  await modal.getByRole('combobox', { name: '统计时间' }).click()
  await page.getByRole('option', { name: '近 7 天' }).click()
  await expect(budget).toHaveValue('1500')
  await budget.press('Enter')
  await expect(modal.getByText('个人 Token 预算已保存')).toBeVisible()
  await expect(save).toBeDisabled()
  await expect(modal.locator('.sidebar-user')).not.toContainText('未保存的昵称')
  await button('个人信息').click()
  await expect(nickname).toHaveValue('未保存的昵称')
  await nickname.fill('预算测试')
  await button('保存个人信息').click()
  await expect(modal.getByText('个人信息已保存')).toBeVisible()
  await page.reload()
  await settings(page, '用量记录')
  await expect(budget).toHaveValue('1500')
  await expect(modal.locator('.sidebar-user')).toContainText('预算测试')
  await button('模型配置').click()
  await modal.getByPlaceholder('https://api.openai.com/v1').fill('http://127.0.0.1:18096/v1')
  await modal.getByPlaceholder('模型 ID').fill('pricing-fixture')
  await button('验证并启用').click()
  await expect(modal.getByText('已启用', { exact: true })).toBeVisible()
  await button('测试连接').click()
  await expect(modal.locator('.connection-result')).toContainText('已达个人 Token 预算')
  await button('用量记录').click()
  await expect(modal.locator('.metric strong').last()).toHaveText('1,500')
  await budget.fill('0')
  await budget.press('Tab')
  await expect(save).toBeFocused()
  await save.click()
  await expect(modal.getByText('个人 Token 预算已保存')).toBeVisible()
  await button('模型配置').click()
  await button('测试连接').click()
  await expect(modal.locator('.connection-result')).toContainText('连接测试通过')
  await button('用量记录').click()
  await expect(budget).toHaveValue('0')
  await expect(modal.locator('.metric strong').last()).toHaveText('3,000')
  expect(errors).toEqual([])
})

test('usage overview, filters, trend CSV and last 100 requests', async ({ page }) => {
  const { button, errors } = await setup(page)
  const modal = page.getByRole('dialog', { name: '个人设置' })
  const choose = async (label: string, name: string) => {
    const control = modal.getByRole('combobox', { name: label })
    await control.scrollIntoViewIfNeeded()
    await control.evaluate(
      () =>
        new Promise<void>((resolve) => requestAnimationFrame(() => requestAnimationFrame(() => resolve()))),
    )
    await control.click()
    await page.getByRole('option', { name, exact: true }).click()
    await expect(modal.locator('.usage')).toHaveAttribute('aria-busy', 'false')
  }
  await settings(page, '用量记录')
  await expect(modal.getByText('暂无用量记录', { exact: true })).toBeVisible()
  const metrics = modal.locator('.metric strong')
  await expect(metrics).toHaveText(['—', '0', '0'])
  const names = ['deepseek-chat', 'text-embedding-3-small', 'qwen3-rerank']
  let fail = false
  await page.route('**/api/v1/models/usage', async (route) => {
    if (fail) return route.fulfill({ status: 500, json: { error: 'error' } })
    const { Days, Model, Group } = route.request().postDataJSON()
    const date = (offset: number) => new Date(Date.UTC(2026, 11, 29 - offset)).toISOString().slice(0, 10)
    const numbers = [
      36782, 14138, 6350, 11603, 9645, 3261, 1482, 2850, 0, 9500, 14520, 8904, 4200, 1122, 3869, 14030, 20077,
      9875, 1420, 0, 5380, 8302, 5688, 2549, 496, 4502, 3060, 0, 2189, 4776,
    ]
    const records = Array.from({ length: Days * 2 }, (_, i) =>
      names.flatMap((model, k) => {
        const total = Math.round(numbers[i % numbers.length] * (i < 30 ? 1 : 0.4))
        const embedding = Math.round(total * 0.2),
          rerank = Math.round(total * 0.1)
        const n = [total - embedding - rerank, embedding, rerank][k]
        if ((Model && Model !== model) || !n) return []
        const qty = [4, 2, 1][k]
        return Array.from({ length: qty }, (_, j) => {
          const tokens = Math.floor(n / qty) + (j < n % qty ? 1 : 0)
          return {
            ID: 'request-' + i + '-' + k + '-' + j,
            Model: model,
            Purpose:
              k === 0 ? ['生成课程', '学习助手', '试题复核', '学习助手'][j] : ['', '向量化', '重排序'][k],
            CreatedAt: date(i) + 'T' + (17 - j) + ':25:15Z',
            Status: 'ok',
            Millis: 572 + i + j * 10,
            Quality: k === 2 ? 'estimated' : 'reported',
            Tokens: tokens,
            Cost: k === 2 ? 0 : (tokens * (k === 1 ? 1 : 4)) / 1e6,
            OutputTokens: k === 0 ? Math.floor(tokens * 0.25) : 0,
          }
        })
      }),
    )
    const current = records
      .slice(0, Days)
      .flat()
      .sort((a, b) => b.CreatedAt.localeCompare(a.CreatedAt))
    const keys = [...new Set(current.map((r) => (Group === 'model' ? r.Model : r.Purpose)))]
    const Groups = keys.map((Key) => {
      const rows = current.filter((r) => (Group === 'model' ? r.Model : r.Purpose) === Key)
      const Tokens = rows.reduce((a, b) => a + b.Tokens, 0)
      const OutputTokens = rows.reduce((a, b) => a + b.OutputTokens, 0)
      return {
        Key,
        Calls: rows.length,
        Cost: rows.reduce((a, b) => a + b.Cost, 0),
        Failed: 0,
        Unknown: 0,
        Unpriced: rows.filter((r) => r.Cost === 0).length,
        Estimated: rows.filter((r) => r.Quality === 'estimated').length,
        Tokens,
        InputTokens: Tokens - OutputTokens,
        OutputTokens,
        CacheRead: OutputTokens ? 2000 : null,
        CacheWrite: OutputTokens ? 0 : null,
      }
    })
    await route.fulfill({
      json: {
        From: date(Days - 1),
        Through: date(0),
        Models: names,
        Groups,
        Daily: records.map((rows, i) => ({ Key: date(i), Tokens: rows.reduce((a, b) => a + b.Tokens, 0) })),
        Recent: current.slice(0, 100),
      },
    })
  })
  await button('刷新').click()
  const table = modal.getByRole('table', { name: '最近 100 次请求' })
  await expect(table.locator('tbody tr')).toHaveCount(100)
  await expect(metrics.nth(1)).toHaveText('189')
  await expect(modal.getByRole('table', { name: '用量分布' }).locator('tbody tr')).toHaveCount(3)
  await page.mouse.move(1, 1)
  await page.screenshot({ path: test.info().outputPath('usage.png'), animations: 'disabled' })
  await modal
    .locator('.settings-content')
    .evaluate(
      (el) =>
        (el.scrollTop =
          el.querySelector('.table-wrap')!.getBoundingClientRect().top - el.getBoundingClientRect().top - 72),
    )
  await page.screenshot({ path: test.info().outputPath('usage-tables.png'), animations: 'disabled' })
  await choose('统计时间', '近 7 天')
  await expect(metrics.nth(1)).toHaveText('49')
  await expect(table.locator('tbody tr')).toHaveCount(49)
  await modal.locator('.settings-content').evaluate((el) => (el.scrollTop = 0))
  const chart = modal.getByRole('slider', { name: 'Token 用量趋势' })
  await chart.focus()
  await chart.press('End')
  await expect(chart).toHaveAttribute('aria-valuetext', /2026-12-29.*36,782/)
  await chart.press('ArrowLeft')
  await expect(chart).toHaveAttribute('aria-valuetext', /2026-12-28/)
  await page.getByRole('checkbox', { name: '上一周期' }).check()
  await chart.press('Home')
  await expect(chart).toHaveAttribute('aria-valuetext', /2026-12-23.*上一周期/)
  await page.screenshot({ path: test.info().outputPath('usage-compare.png'), animations: 'disabled' })
  const download = page.waitForEvent('download')
  await button('导出').click()
  const file = await download
  const csv = (await (await import('node:fs/promises')).readFile(await file.path(), 'utf8'))
    .trim()
    .split('\r\n')
  expect(csv).toHaveLength(8)
  expect(csv[7]).toMatch(/^2026-12-29,2026-12-29,36782,2026-12-22,2026-12-22,2850$/)
  await choose('统计粒度', '按周')
  await expect(chart).toHaveAttribute('aria-valuemax', '0')
  await choose('筛选模型', 'qwen3-rerank')
  await expect(metrics.nth(0)).toHaveText('—')
  await expect(metrics.nth(1)).toHaveText('7')
  await choose('用量分布分组', '按用途')
  await expect(modal.getByRole('table', { name: '用量分布' })).toContainText('重排序')
  await choose('统计时间', '近 90 天')
  await expect(chart).toHaveAttribute('aria-valuemax', '12')
  for (const width of [1024, 940, 768, 390, 320]) {
    await page.setViewportSize({ width, height: 780 })
    await modal.locator('.settings-content').evaluate((el) => (el.scrollTop = 0))
    expect(
      await modal.locator('.settings-content').evaluate((el) => el.scrollWidth - el.clientWidth),
    ).toBeLessThanOrEqual(1)
    if (width === 390)
      await page.screenshot({ path: test.info().outputPath('usage-narrow.png'), animations: 'disabled' })
  }
  fail = true
  await modal.getByRole('button', { name: '刷新' }).click()
  await expect(modal.getByRole('alert')).toContainText('加载失败')
  fail = false
  await modal.getByRole('button', { name: '重试' }).click()
  await expect(table).toBeVisible()
  expect(errors).toEqual([])
})

test('split token prices persist and account for cache reads once', async ({ page }) => {
  const { button, errors } = await setup(page)
  await settings(page, '模型配置')
  const modal = page.getByRole('dialog', { name: '个人设置' })
  const rates = modal.locator('.prices input')
  const input = rates.nth(0),
    hit = rates.nth(1),
    output = rates.nth(2)
  await modal.getByPlaceholder('https://api.openai.com/v1').fill('http://127.0.0.1:18096/v1')
  await modal.getByPlaceholder('模型 ID').fill('pricing-fixture')
  await input.fill('4')
  await input.press('Tab')
  await expect(hit).toBeFocused()
  await hit.fill('0.5')
  await output.fill('-1')
  expect(await output.evaluate((el: HTMLInputElement) => el.validity.rangeUnderflow)).toBe(true)
  await output.fill('8')
  await output.press('Tab')
  await page.mouse.move(2, 2)
  await page.screenshot({ path: test.info().outputPath('split-pricing.png'), animations: 'disabled' })
  await button('验证并启用').click()
  await expect(modal.getByText('已启用', { exact: true })).toBeVisible()
  await button('用量记录').click()
  const metrics = modal.locator('.metric strong')
  await expect(metrics).toHaveText(['¥0.0052', '1', '1,500'])
  const group = modal.getByRole('table', { name: '用量分布' })
  const recent = modal.getByRole('table', { name: '最近 100 次请求' })
  await group.locator('summary').click()
  await expect(group.locator('.breakdown div')).toHaveText([
    '输入（未命中）¥0.0008',
    '输入（命中）¥0.0004',
    '输出¥0.004',
  ])
  await recent.locator('summary').press('Enter')
  await expect(recent.locator('.breakdown')).toBeVisible()
  await expect(recent.locator('.breakdown div')).toHaveText([
    '输入（未命中）¥0.0008',
    '输入（命中）¥0.0004',
    '输出¥0.004',
  ])
  await modal.locator('.settings-content').evaluate((el) => (el.scrollTop = el.scrollHeight))
  await modal.locator('.toast').first().waitFor({ state: 'hidden' })
  await page.screenshot({ path: test.info().outputPath('split-costs.png'), animations: 'disabled' })
  await button('关闭设置').click()
  await page.reload()
  await settings(page, '模型配置')
  await expect(input).toHaveValue('4')
  await expect(hit).toHaveValue('0.5')
  await expect(output).toHaveValue('8')
  await output.fill('16')
  await expect(modal.getByText('修改未保存')).toBeVisible()
  await button('撤销修改').click()
  await expect(output).toHaveValue('8')
  await hit.fill('')
  await button('验证并启用').click()
  await expect(modal.getByText('已启用', { exact: true })).toBeVisible()
  await button('用量记录').click()
  await expect(metrics).toHaveText(['¥0.0132', '2', '3,000'])
  await expect(recent.locator('summary')).toHaveText(['¥0.008', '¥0.0052'])
  await button('模型配置').click()
  await expect(hit).toHaveValue('')
  await input.fill('0')
  await output.fill('0')
  await button('验证并启用').click()
  await expect(modal.getByText('已启用', { exact: true })).toBeVisible()
  await button('用量记录').click()
  await expect(metrics).toHaveText(['¥0.0132', '3', '4,500'])
  await expect(recent.locator('summary').first()).toHaveText('¥0.00')
  await button('模型配置').click()
  await expect(input).toHaveValue('0')
  for (const kind of ['向量模型', '重排序']) {
    await button(kind).click()
    await expect(rates).toHaveCount(0)
    await expect(modal.getByLabel(/输入单价/)).toBeVisible()
  }
  await button('生成模型').click()
  for (const width of [940, 768, 390, 320]) {
    await page.setViewportSize({ width, height: 760 })
    await expect(rates).toHaveCount(3)
    expect(
      await modal.locator('.settings-content').evaluate((el) => el.scrollWidth - el.clientWidth),
    ).toBeLessThanOrEqual(1)
  }
  expect(errors).toEqual([])
})

test('price preview never submits credentials or leaks a quote to another model', async ({ page }) => {
  const { button, errors } = await setup(page)
  await settings(page, '模型配置')
  await page.locator('.provider-value').click()
  const search = page.getByRole('combobox', { name: '搜索服务商' })
  await search.fill('深度求索')
  await search.press('Enter')
  const id = page.getByPlaceholder('模型 ID')
  await expect(button('查询价格')).toBeDisabled()
  await id.fill('deepseek-flash')
  await id.press('Escape')
  const key = page.getByLabel('API 密钥')
  await key.fill('ui-test-only')
  const prices = page.locator('.price-fields input')
  await prices.first().fill('25')
  let calls = 0
  await page.route('**/models/price', async (route) => {
    const input = route.request().postDataJSON()
    expect(Object.keys(input).sort()).toEqual(['AI', 'Kind', 'Name', 'Provider', 'URL'])
    expect(input.Provider).toBe('deepseek')
    expect(input.AI).toBe(false)
    calls++
    if (calls === 2) return route.fulfill({ status: 400, json: { error: '未查到报价' } })
    if (calls === 3) await new Promise((resolve) => setTimeout(resolve, 450))
    const CNY = { input: 1, cache_read: 0.02, output: 4 }
    await route.fulfill({
      json: {
        ...input,
        ID: 'preview',
        CreatedAt: new Date().toISOString(),
        Quote: {
          Source: 'official',
          SourceURL: 'https://api-docs.deepseek.com/zh-cn/quick_start/pricing/',
          CNY,
          Original: CNY,
          Currency: 'CNY',
          Peak: { input: 2, cache_read: 0.04, output: 8 },
        },
      },
    })
  })
  await button('查询价格').press('Enter')
  const quote = page.getByRole('region', { name: '价格预览' })
  await expect(quote).toContainText('高峰')
  await expect(prices.first()).toHaveValue('25')
  await expect(key).toHaveValue('ui-test-only')
  await page.mouse.move(0, 0)
  await page.screenshot({ path: test.info().outputPath('price-preview.png'), animations: 'disabled' })
  for (const width of [940, 390, 320]) {
    await page.setViewportSize({ width, height: 760 })
    expect(
      await page.locator('.settings-content').evaluate((e) => e.scrollWidth - e.clientWidth),
    ).toBeLessThanOrEqual(1)
  }
  await page.setViewportSize({ width: 1366, height: 860 })
  await button('填入单价').click()
  await expect(prices.first()).toHaveValue('1')
  await expect(prices.nth(1)).toHaveValue('0.02')
  await expect(prices.last()).toHaveValue('4')
  await button('查询价格').click()
  await expect(page.locator('.lookup [role=alert]')).toHaveText('未查到报价')
  await expect(prices.first()).toHaveValue('1')
  await button('查询价格').click()
  await expect(button('取消查询')).toBeVisible()
  await id.fill('deepseek-v4-pro')
  await id.press('Escape')
  await expect(prices.first()).toHaveValue('')
  await expect(page.locator('.lookup .meta')).toHaveCount(0)
  await page.waitForTimeout(500)
  await expect(quote).toHaveCount(0)
  await expect(button('查询价格')).toBeEnabled()
  expect(errors).toEqual([])
})

test('official price pages bind to the selected model and reject external links', async ({ page }) => {
  const { button, errors } = await setup(page)
  await settings(page, '模型配置')
  await button('重排序').click()
  await page.locator('.provider-value').click()
  const search = page.getByRole('combobox', { name: '搜索服务商' })
  await search.fill('阿里云')
  await search.press('Enter')
  const id = page.getByPlaceholder('模型 ID')
  await id.fill('qwen3-rerank')
  await id.press('Escape')
  await button('指定官网页面').press('Enter')
  const field = page.getByLabel('官方定价页面链接')
  await expect(field).toBeFocused()
  await field.fill('https://example.invalid/qwen3-rerank')
  await field.press('Enter')
  await expect(page.locator('.lookup [role=alert]')).toContainText('help.aliyun.com')
  await field.press('Escape')
  await expect(button('指定官网页面')).toBeFocused()
  await button('指定官网页面').click()
  await field.fill('https://help.aliyun.com/zh/model-studio/qwen3-rerank')
  await button('从此页查价').click()
  await expect(page.locator('.lookup [role=alert]')).toContainText('请先启用')
  for (const width of [960, 390, 320]) {
    await page.setViewportSize({ width, height: 760 })
    expect(
      await page.locator('.settings-content').evaluate((el) => el.scrollWidth - el.clientWidth),
    ).toBeLessThanOrEqual(1)
  }
  await id.fill('gte-rerank-v2')
  await id.press('Escape')
  await expect(field).toHaveCount(0)
  await button('指定官网页面').click()
  await expect(field).toHaveValue('')
  expect(errors).toEqual([])
})

test('home recent reading limit and separate task badges', async ({ page }) => {
  await setup(page)
  await page.route('**/api/v1/workspace', async (route) => {
    const response = await route.fetch()
    const w = await response.json()
    w.Documents = [{ ID: 'doc', Status: 'ready' }]
    w.Courses = [
      {
        ID: 'c',
        Title: '数学',
        DocumentID: 'doc',
        Chapters: [1, 2, 3, 4].map((i) => ({ Title: '章节' + i })),
      },
    ]
    w.Plans = [{ ID: 'p', Title: '数学', CourseID: 'c', Timezone: 'UTC' }]
    w.Tasks = [0, 1, 2, 3].map((i) => ({
      ID: String(i),
      CourseID: 'c',
      PlanID: 'p',
      Chapter: i,
      Status: i ? 'learning' : 'new',
      UpdatedAt: '2025-01-0' + (i + 1),
      Date: i ? new Date().toISOString().slice(0, 10) : '2020-01-01',
      Concepts: Array(i ? 12 : 1).fill('concept'),
      Minutes: [7, 28, 105, 30][i],
    }))
    await route.fulfill({ response, json: w })
  })
  await page.reload()
  await expect(page.locator('.recent .task-title')).toHaveText(['章节4', '章节3', '章节2'])
  await expect(page.locator('.recent button')).toHaveCount(3)
  const recentRow = page.locator('.recent button').first()
  await recentRow.hover()
  expect((await recentRow.boundingBox())!.x).toBe((await page.locator('.recent-label').boundingBox())!.x)
  expect((await recentRow.locator('.grow').boundingBox())!.x - (await recentRow.boundingBox())!.x).toBe(12)
  await expect(page.locator('.task-tags .overdue')).toHaveText('逾期任务')
  await expect(page.locator('.task-tags .today')).toHaveCount(3)
  await expect(page.locator('.task-tags').getByText('学习中', { exact: true })).toHaveCount(3)
  for (const row of [page.locator('.task-row').first(), page.locator('.recent button').first()]) {
    await row.hover()
    await expect(row).toHaveCSS('border-radius', '10px')
  }
  for (const width of [1366, 940, 390]) {
    await page.setViewportSize({ width, height: 800 })
    for (const column of ['first', 'last']) {
      const offsets = await page
        .locator('.task-tags .badge:' + column + '-child')
        .evaluateAll((tags) => tags.map((tag) => tag.getBoundingClientRect().x))
      expect(new Set(offsets).size).toBe(1)
    }
  }
  await page.setViewportSize({ width: 390, height: 800 })
  expect(
    await page.locator('.task-row').evaluateAll((rows) => rows.every((r) => r.scrollWidth <= r.clientWidth)),
  ).toBe(true)
})

for (const [state, label] of [
  ['failed', '处理失败'],
  ['canceled', '已取消'],
]) {
  test(state + ' generation retry icon beside status', async ({ page }) => {
    const { button } = await setup(page)
    await page.route('**/api/v1/workspace', async (route) => {
      const response = await route.fetch()
      const data = await response.json()
      data.Generations = [
        { ID: state + '-job', TaskType: 'paper', Status: state, CreatedAt: new Date().toISOString() },
      ]
      await route.fulfill({ response, json: data })
    })
    await page.route('**/api/v1/generations/action', (route) => route.fulfill({ json: {} }))
    await button('生成任务').click()
    await button('刷新').click()
    const retry = button('重试')
    await expect(retry.locator('svg')).toBeVisible()
    await expect(retry).toHaveText('')
    const status = (await page.getByText('试卷与复核 · ' + label).boundingBox())!
    const icon = (await retry.boundingBox())!
    expect(icon.x - status.x - status.width).toBeCloseTo(4, 0)
    expect(icon.y + icon.height / 2).toBeCloseTo(status.y + status.height / 2, 0)
    for (const activate of [() => retry.click(), () => retry.press('Enter')]) {
      await expect(page.locator('.pending')).toHaveCount(0)
      const request = page.waitForRequest('**/api/v1/generations/action', { timeout: 5000 })
      await activate()
      expect((await request).postDataJSON()).toEqual({ ID: state + '-job', Action: 'retry' })
      await expect(page.locator('.pending')).toHaveCount(0)
    }
  })
}
