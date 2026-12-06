// This file is generated in the same shape as Wails v3 TypeScript bindings.

import { Call as $Call, CancellablePromise as $CancellablePromise } from "@wailsio/runtime";
import type * as model$0 from "./internal/model/models.js";

/**
 * GetNetworkInfo 获取当前系统的网络接口信息及实时传输速率。
 */
export function GetNetworkInfo(): $CancellablePromise<model$0.NetworkInfo[] | null> {
    return $Call.ByName("main.NetworkService.GetNetworkInfo");
}
