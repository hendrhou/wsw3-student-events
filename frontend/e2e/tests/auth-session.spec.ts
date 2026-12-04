import { expect, test } from "@playwright/test";
import { devUiLogin } from "../helpers";

test.describe("Authentication session lifecycle", () => {
  test("restores a valid session after reload", async ({ page }) => {
    await devUiLogin(page, "student");

    await page.reload();

    await expect(page).toHaveURL(/\/events$/);
    await expect(
      page.getByRole("heading", { name: "Discover events" })
    ).toBeVisible();
  });

  test("rejects an invalid stored JWT", async ({ page }) => {
    await devUiLogin(page, "student");

    await page.evaluate(() => {
      localStorage.setItem("cp_auth_token", "invalid-test-token");
    });

    await page.reload();

    await expect(page).toHaveURL(/\/login/);

    expect(await page.evaluate(() => ({
      token: localStorage.getItem("cp_auth_token"),
      user: localStorage.getItem("cp_auth_user"),
    }))).toEqual({
      token: null,
      user: null,
    });
  });

  test("signs out when an active session receives 401", async ({ page }) => {
    await devUiLogin(page, "student");

    await expect(
      page.getByRole("heading", { name: "Discover events" })
    ).toBeVisible();

    await page.evaluate(() => {
      localStorage.setItem("cp_auth_token", "invalid-test-token");
    });

    const rejectedRequest = page.waitForResponse(
      response =>
        response.url().endsWith("/tickets") &&
        response.status() === 401
    );

    await page.getByRole("link", { name: "My Tickets" }).click();

    await rejectedRequest;

    await expect(page).toHaveURL(/\/login/);

    expect(await page.evaluate(() => ({
      token: localStorage.getItem("cp_auth_token"),
      user: localStorage.getItem("cp_auth_user"),
    }))).toEqual({
      token: null,
      user: null,
    });
  });

test("fetches fresh tickets after switching accounts", async ({ page }) => {
  await devUiLogin(page, "student");

  const firstRequest = page.waitForResponse(
    response =>
      response.url().endsWith("/tickets") &&
      response.status() === 200
  );

  await page.getByRole("link", { name: "My Tickets" }).click();

  const firstResponse = await firstRequest;
  const firstAuthorization =
    await firstResponse.request().headerValue("authorization");

  expect(firstAuthorization).toBeTruthy();

  // Sign out without reloading the application.
  await page.getByRole("button", { name: /account menu/i }).click();
  await page.getByRole("menuitem", { name: "Log out" }).click();

  await expect(page).toHaveURL(/\/login/);

  // Sign in as another user without page.goto().
  await page.getByText("Developer access (local only)").click();
  await page.getByRole("button", {
    name: "Enter as Olga (organiser)"
  }).click();

  await expect(page).toHaveURL(/\/organiser$/);

  await page.getByRole("button", {
    name: "Student",
    exact: true
  }).click();

  await expect(page).toHaveURL(/\/events$/);

  const secondRequest = page.waitForResponse(
    response =>
      response.url().endsWith("/tickets") &&
      response.status() === 200
  );

  await page.getByRole("link", { name: "My Tickets" }).click();

  const secondResponse = await secondRequest;
  const secondAuthorization =
    await secondResponse.request().headerValue("authorization");

  expect(secondAuthorization).toBeTruthy();
  expect(secondAuthorization).not.toBe(firstAuthorization);
});
});