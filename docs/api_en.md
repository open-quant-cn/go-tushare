# API catalog

[Home](../README_EN.md) · [Usage guide](usage_en.md) · [简体中文](api.md)

[Stocks](#stocks) · [ETFs](#etfs) · [Indices](#indices) · [Mutual funds](#mutual-funds) · [Bonds](#bonds) · [Foreign exchange](#foreign-exchange) · [Hong Kong stocks](#hong-kong-stocks) · [US stocks](#us-stocks) · [Macroeconomics](#macroeconomics) · [LLM corpus](#llm-corpus) · [Futures](#futures) · [Spot](#spot) · [Options](#options) · [Factors](#factors)

Browse 277 endpoints by [TuShare category](https://tushare.pro/document/2). Select a dataset to open the official documentation in Chinese, or a Go method to see its parameters, return fields, and implementation.

For example, search for `daily_basic` or “Daily fundamentals” to find `Stock.DailyFundamentals`. Call it on your client as `api.Stock.DailyFundamentals`.

- ✅ means the SDK implements the endpoint. TuShare controls access for your account.
- Points indicate the minimum required. Trial tiers have restrictions. See the linked documentation for current request rates, row limits, and full access requirements.
- Endpoints marked “Separate access” have no points threshold. Request them in the [permission center](https://tushare.pro/weborder/#/permission); the linked page names the permission.
- The total covers implemented endpoints only. If a dataset is missing, check the [excluded endpoints](#excluded-endpoints).

## [Stocks](https://tushare.pro/document/2?doc_id=14)

### Basic Data

| Dataset | TuShare API | Go method | Min. points | Status |
| --- | --- | --- | ---: | :---: |
| [Company profiles](https://tushare.pro/document/2?doc_id=112) | `stock_company` | [`Stock.Company`](../tushare/stock_company.go) | 120 | ✅ |
| [Upcoming IPOs](https://tushare.pro/document/2?doc_id=123) | `new_share` | [`Stock.NewShare`](../tushare/stock_new_share.go) | 120 | ✅ |
| [Stock listings](https://tushare.pro/document/2?doc_id=25) | `stock_basic` | [`Stock.StockBasic`](../tushare/stock_basic.go) | 2000 | ✅ |
| [Trading calendar](https://tushare.pro/document/2?doc_id=26) | `trade_cal` | [`Stock.TradeCalender`](../tushare/stock_trade_cal.go) | 2000 | ✅ |
| [Company executives](https://tushare.pro/document/2?doc_id=193) | `stk_managers` | [`Stock.Managers`](../tushare/stock_managers.go) | 2000 | ✅ |
| [Executive pay and holdings](https://tushare.pro/document/2?doc_id=194) | `stk_rewards` | [`Stock.Rewards`](../tushare/stock_rewards.go) | 2000 | ✅ |
| [BSE stock code changes](https://tushare.pro/document/2?doc_id=375) | `bse_mapping` | [`Stock.BSEMapping`](../tushare/stock_bse_mapping.go) | 2000 | ✅ |
| [Special treatment (ST) stocks](https://tushare.pro/document/2?doc_id=397) | `stock_st` | [`Stock.ST`](../tushare/stock_st.go) | 3000 | ✅ |
| [Stock Connect eligible stocks](https://tushare.pro/document/2?doc_id=398) | `stock_hsgt` | [`Stock.HSGT`](../tushare/stock_hsgt.go) | 3000 | ✅ |
| [Historical stock listings](https://tushare.pro/document/2?doc_id=262) | `bak_basic` | [`Stock.History`](../tushare/stock_history.go) | 5000 | ✅ |
| [ST risk warnings](https://tushare.pro/document/2?doc_id=423) | `st` | [`Stock.STRisk`](../tushare/stock_st_risk.go) | 6000 | ✅ |
| [Pre-market share capital](https://tushare.pro/document/2?doc_id=329) | `stk_premarket` | [`Stock.DailyPremarketShareCapital`](../tushare/stock_daily_premarket_share_capital.go) | Separate access | ✅ |

### Quotes

| Dataset | TuShare API | Go method | Min. points | Status |
| --- | --- | --- | ---: | :---: |
| [Daily bars](https://tushare.pro/document/2?doc_id=27) | `daily` | [`Stock.DailyBar`](../tushare/stock_daily_bar.go) | 120 (trial) | ✅ |
| [Weekly bars](https://tushare.pro/document/2?doc_id=144) | `weekly` | [`Stock.WeeklyBar`](../tushare/stock_weekly_bar.go) | 2000 | ✅ |
| [Monthly bars](https://tushare.pro/document/2?doc_id=145) | `monthly` | [`Stock.MonthlyBar`](../tushare/stock_monthly_bar.go) | 2000 | ✅ |
| [Weekly and monthly bars updated daily](https://tushare.pro/document/2?doc_id=336) | `stk_weekly_monthly` | [`Stock.PeriodicBarSnapshot`](../tushare/stock_periodic_bar_snapshot.go) | 2000 | ✅ |
| [Adjusted weekly and monthly bars](https://tushare.pro/document/2?doc_id=365) | `stk_week_month_adj` | [`Stock.PeriodicBarAdjuestedSnapshot`](../tushare/stock_periodic_bar_adjuested_snapshot.go) | 2000 | ✅ |
| [Adjustment factors](https://tushare.pro/document/2?doc_id=28) | `adj_factor` | [`Stock.AdjustmentFactor`](../tushare/stock_adj_factor.go) | 2000 | ✅ |
| [Daily fundamentals](https://tushare.pro/document/2?doc_id=32) | `daily_basic` | [`Stock.DailyFundamentals`](../tushare/stock_daily_fundamentals.go) | 2000 | ✅ |
| [Daily price limits](https://tushare.pro/document/2?doc_id=183) | `stk_limit` | [`Stock.DailyPriceLimit`](../tushare/stock_daily_price_limit.go) | 2000 | ✅ |
| [Suspensions and resumptions](https://tushare.pro/document/2?doc_id=214) | `suspend_d` | [`Stock.TradingSuspension`](../tushare/stock_trading_suspension.go) | 2000 | ✅ |
| [Extended daily bars](https://tushare.pro/document/2?doc_id=255) | `bak_daily` | [`Stock.DailyBarExtended`](../tushare/stock_daily_bar_extended.go) | 5000 | ✅ |
| [Real-time A-share daily bars](https://tushare.pro/document/2?doc_id=372) | `rt_k` | [`Stock.RealtimeDailyBar`](../tushare/stock_realtime_daily_bar.go) | Separate access | ✅ |
| [Historical A-share minute bars](https://tushare.pro/document/2?doc_id=370) | `stk_mins` | [`Stock.MinuteBar`](../tushare/stock_minute_bar.go) | Separate access | ✅ |
| [Real-time A-share minute bars](https://tushare.pro/document/2?doc_id=374) | `rt_min` | [`Stock.RealtimeMinuteBar`](../tushare/stock_realtime_minute_bar.go) | Separate access | ✅ |
| [Intraday A-share minute history](https://tushare.pro/document/2?doc_id=457) | `rt_min_daily` | [`Stock.RealtimeMinuteBarDaily`](../tushare/stock_realtime_minute_bar_daily.go) | Separate access | ✅ |

### Financials

| Dataset | TuShare API | Go method | Min. points | Status |
| --- | --- | --- | ---: | :---: |
| [Income statements](https://tushare.pro/document/2?doc_id=33) | `income` | [`Stock.IncomeStatement`](../tushare/stock_income_statement.go) | 2000 | ✅ |
| [Balance sheets](https://tushare.pro/document/2?doc_id=36) | `balancesheet` | [`Stock.BalanceSheet`](../tushare/stock_balance_sheet.go) | 2000 | ✅ |
| [Cash flow statements](https://tushare.pro/document/2?doc_id=44) | `cashflow` | [`Stock.CashFlowStatement`](../tushare/stock_cash_flow_statement.go) | 2000 | ✅ |
| [Earnings forecasts](https://tushare.pro/document/2?doc_id=45) | `forecast` | [`Stock.EarningsForecast`](../tushare/stock_earnings_forecast.go) | 2000 | ✅ |
| [Preliminary earnings](https://tushare.pro/document/2?doc_id=46) | `express` | [`Stock.EarningsExpress`](../tushare/stock_earnings_express.go) | 2000 | ✅ |
| [Dividends and stock distributions](https://tushare.pro/document/2?doc_id=103) | `dividend` | [`Stock.Dividend`](../tushare/stock_dividend.go) | 2000 | ✅ |
| [Financial indicators](https://tushare.pro/document/2?doc_id=79) | `fina_indicator` | [`Stock.FinancialIndicators`](../tushare/stock_financial_indicators.go) | 2000 | ✅ |
| [Audit opinions](https://tushare.pro/document/2?doc_id=80) | `fina_audit` | [`Stock.FinancialAudit`](../tushare/stock_financial_audit.go) | 2000 | ✅ |
| [Revenue breakdown](https://tushare.pro/document/2?doc_id=81) | `fina_mainbz` | [`Stock.FinancialMainBusiness`](../tushare/stock_financial_main_business.go) | 2000 | ✅ |
| [Financial disclosure schedule](https://tushare.pro/document/2?doc_id=162) | `disclosure_date` | [`Stock.FinancialDisclosureSchedule`](../tushare/stock_financial_disclosure_schedule.go) | 2000 | ✅ |

### Reference Data

| Dataset | TuShare API | Go method | Min. points | Status |
| --- | --- | --- | ---: | :---: |
| [Top 10 shareholders](https://tushare.pro/document/2?doc_id=61) | `top10_holders` | [`Stock.Top10Shareholder`](../tushare/stock_top10_shareholder.go) | 2000 | ✅ |
| [Top 10 free-float shareholders](https://tushare.pro/document/2?doc_id=62) | `top10_floatholders` | [`Stock.Top10FloatShareholder`](../tushare/stock_top10_float_shareholder.go) | 2000 | ✅ |
| [Share pledge statistics](https://tushare.pro/document/2?doc_id=110) | `pledge_stat` | [`Stock.SharePledgeStatistics`](../tushare/stock_share_pledge_statistics.go) | 2000 | ✅ |
| [Share pledge details](https://tushare.pro/document/2?doc_id=111) | `pledge_detail` | [`Stock.SharePledgeDetail`](../tushare/stock_share_pledge_detail.go) | 2000 | ✅ |
| [Share buybacks](https://tushare.pro/document/2?doc_id=124) | `repurchase` | [`Stock.ShareRepurchase`](../tushare/stock_share_repurchase.go) | 2000 | ✅ |
| [Block trades](https://tushare.pro/document/2?doc_id=161) | `block_trade` | [`Stock.BlockTrade`](../tushare/stock_block_trade.go) | 2000 | ✅ |
| [Shareholder counts](https://tushare.pro/document/2?doc_id=166) | `stk_holdernumber` | [`Stock.ShareholderCount`](../tushare/stock_shareholder_count.go) | 2000 | ✅ |
| [Changes in shareholdings](https://tushare.pro/document/2?doc_id=175) | `stk_holdertrade` | [`Stock.ShareholdingChange`](../tushare/stock_shareholding_change.go) | 2000 | ✅ |
| [Additional share offerings](https://tushare.pro/document/2?doc_id=494) | `stk_seasoned` | [`Stock.ShareIssuance`](../tushare/stock_share_issuance.go) | 2000 | ✅ |
| [Restricted share unlocks](https://tushare.pro/document/2?doc_id=160) | `share_float` | [`Stock.ShareUnlock`](../tushare/stock_share_unlock.go) | 5000 | ✅ |
| [Abnormal price movements](https://tushare.pro/document/2?doc_id=451) | `stk_shock` | [`Stock.StockAbnormalMovement`](../tushare/stock_abnormal_movement.go) | 6000 | ✅ |
| [Severe price movements](https://tushare.pro/document/2?doc_id=452) | `stk_high_shock` | [`Stock.StockSevereAbnormalMovement`](../tushare/stock_severe_abnormal_movement.go) | 6000 | ✅ |
| [Exchange watchlist](https://tushare.pro/document/2?doc_id=453) | `stk_alert` | [`Stock.ExchangeWatchlist`](../tushare/stock_exchange_watchlist.go) | 6000 | ✅ |
| [Foreign investor holdings](https://tushare.pro/document/2?doc_id=559) | `fgn_hold` | [`Stock.ForeignInvestorHolding`](../tushare/stock_foreign_investor_holding.go) | 6000 | ✅ |
| [Tender offers](https://tushare.pro/document/2?doc_id=560) | `tender_offer` | [`Stock.TenderOffer`](../tushare/stock_tender_offer.go) | 6000 | ✅ |

### Special Data

| Dataset | TuShare API | Go method | Min. points | Status |
| --- | --- | --- | ---: | :---: |
| [Analyst earnings forecasts](https://tushare.pro/document/2?doc_id=292) | `report_rc` | [`Stock.AnalystEarningsForecast`](../tushare/stock_analyst_earnings_forecast.go) | 2000 (trial) | ✅ |
| [Cost basis and profitable positions](https://tushare.pro/document/2?doc_id=293) | `cyq_perf` | [`Stock.DailyChipStatistics`](../tushare/stock_daily_chip_statistics.go) | 5000 | ✅ |
| [Cost distribution](https://tushare.pro/document/2?doc_id=294) | `cyq_chips` | [`Stock.DailyChipDistribution`](../tushare/stock_daily_chip_distribution.go) | 5000 | ✅ |
| [A/H share price ratios](https://tushare.pro/document/2?doc_id=399) | `stk_ah_comparison` | [`Stock.AHSharePriceRatio`](../tushare/stock_ah_share_price_ratio.go) | 5000 | ✅ |
| [Institutional research visits](https://tushare.pro/document/2?doc_id=275) | `stk_surv` | [`Stock.InstitutionalResearchRecord`](../tushare/stock_institutional_research_record.go) | 5000 | ✅ |
| [TD Sequential](https://tushare.pro/document/2?doc_id=364) | `stk_nineturn` | [`Stock.TDSequential`](../tushare/stock_td_sequential.go) | 6000 | ✅ |
| [Monthly broker picks](https://tushare.pro/document/2?doc_id=267) | `broker_recommend` | [`Stock.MonthlyBrokerRecommendation`](../tushare/stock_monthly_broker_recommendation.go) | 6000 | ✅ |
| [Opening auction data](https://tushare.pro/document/2?doc_id=353) | `stk_auction_o` | [`Stock.OpeningAuction`](../tushare/stock_opening_auction.go) | Separate access | ✅ |
| [Closing auction data](https://tushare.pro/document/2?doc_id=354) | `stk_auction_c` | [`Stock.ClosingAuction`](../tushare/stock_closing_auction.go) | Separate access | ✅ |

### Margin & Securities Lending

| Dataset | TuShare API | Go method | Min. points | Status |
| --- | --- | --- | ---: | :---: |
| [Margin trading summary](https://tushare.pro/document/2?doc_id=58) | `margin` | [`Stock.DailyMarginTradingSummary`](../tushare/stock_daily_margin_trading_summary.go) | 2000 | ✅ |
| [Margin trading details](https://tushare.pro/document/2?doc_id=59) | `margin_detail` | [`Stock.DailyMarginTradingDetail`](../tushare/stock_daily_margin_trading_detail.go) | 2000 | ✅ |
| [Eligible securities before market open](https://tushare.pro/document/2?doc_id=326) | `margin_secs` | [`Stock.DailyMarginEligibleSecurity`](../tushare/stock_daily_margin_eligible_security.go) | 2000 | ✅ |
| [Margin refinancing summary](https://tushare.pro/document/2?doc_id=331) | `slb_len` | [`Stock.DailyMarginRefinancingSummary`](../tushare/stock_daily_margin_refinancing_summary.go) | 2000 | ✅ |
| [Daily margin market statistics](https://tushare.pro/document/2?doc_id=539) | `margin_mkt_d` | [`Stock.DailyMarginMarketStatistics`](../tushare/stock_daily_margin_market_statistics.go) | 6000 | ✅ |
| [Monthly margin market statistics](https://tushare.pro/document/2?doc_id=540) | `margin_mkt_m` | [`Stock.MonthlyMarginMarketStatistics`](../tushare/stock_monthly_margin_market_statistics.go) | 6000 | ✅ |
| [Margin collateral statistics](https://tushare.pro/document/2?doc_id=541) | `margin_coll` | [`Stock.DailyMarginCollateralStatistics`](../tushare/stock_daily_margin_collateral_statistics.go) | 6000 | ✅ |

### Money Flow

| Dataset | TuShare API | Go method | Min. points | Status |
| --- | --- | --- | ---: | :---: |
| [Market money flows (DC)](https://tushare.pro/document/2?doc_id=345) | `moneyflow_mkt_dc` | [`Stock.DailyMarketMoneyFlowDC`](../tushare/stock_daily_market_money_flow_dc.go) | 120 (trial) | ✅ |
| [Stock money flows](https://tushare.pro/document/2?doc_id=170) | `moneyflow` | [`Stock.DailyStockMoneyFlow`](../tushare/stock_daily_stock_money_flow.go) | 2000 | ✅ |
| [Stock money flows (DC)](https://tushare.pro/document/2?doc_id=349) | `moneyflow_dc` | [`Stock.DailyStockMoneyFlowDC`](../tushare/stock_daily_stock_money_flow_dc.go) | 5000 | ✅ |
| [Stock money flows (THS)](https://tushare.pro/document/2?doc_id=348) | `moneyflow_ths` | [`Stock.DailyStockMoneyFlowTHS`](../tushare/stock_daily_stock_money_flow_ths.go) | 6000 | ✅ |
| [Theme money flows (THS)](https://tushare.pro/document/2?doc_id=371) | `moneyflow_cnt_ths` | [`Stock.DailyConceptMoneyFlowTHS`](../tushare/stock_daily_concept_money_flow_ths.go) | 6000 | ✅ |
| [Industry money flows (THS)](https://tushare.pro/document/2?doc_id=343) | `moneyflow_ind_ths` | [`Stock.DailyIndustryMoneyFlowTHS`](../tushare/stock_daily_industry_money_flow_ths.go) | 6000 | ✅ |
| [Sector money flows (DC)](https://tushare.pro/document/2?doc_id=344) | `moneyflow_ind_dc` | [`Stock.DailySectorMoneyFlowDC`](../tushare/stock_daily_sector_money_flow_dc.go) | 6000 | ✅ |

### Limit-Up Theme

| Dataset | TuShare API | Go method | Min. points | Status |
| --- | --- | --- | ---: | :---: |
| [Daily top traders](https://tushare.pro/document/2?doc_id=106) | `top_list` | [`Stock.TopList`](../tushare/stock_top_list.go) | 2000 | ✅ |
| [Institutional trades](https://tushare.pro/document/2?doc_id=107) | `top_inst` | [`Stock.TopListInstitution`](../tushare/stock_top_list_institution.go) | 5000 | ✅ |
| [Price limit hits and reversals](https://tushare.pro/document/2?doc_id=298) | `limit_list_d` | [`Stock.DailyPriceLimitList`](../tushare/stock_daily_price_limit_list.go) | 5000 | ✅ |
| [Active trader directory](https://tushare.pro/document/2?doc_id=311) | `hm_list` | [`Stock.HotMoneyList`](../tushare/stock_hot_money_list.go) | 5000 | ✅ |
| [Daily rankings (KP)](https://tushare.pro/document/2?doc_id=347) | `kpl_list` | [`Stock.DailyPriceLimitListKPL`](../tushare/stock_daily_price_limit_list_kpl.go) | 5000 | ✅ |
| [Theme constituents (KP)](https://tushare.pro/document/2?doc_id=351) | `kpl_concept_cons` | [`Stock.ConceptMemberKPL`](../tushare/stock_concept_member_kpl.go) | 5000 | ✅ |
| [Theme indices (TS)](https://tushare.pro/document/2?doc_id=555) | `ts_index` | [`Stock.SectorIndexTS`](../tushare/stock_sector_index_ts.go) | 6000 | ✅ |
| [Theme constituents (TS)](https://tushare.pro/document/2?doc_id=557) | `ts_member` | [`Stock.SectorMemberTS`](../tushare/stock_sector_member_ts.go) | 6000 | ✅ |
| [Theme prices (TS)](https://tushare.pro/document/2?doc_id=556) | `ts_daily` | [`Stock.SectorDailyBarTS`](../tushare/stock_sector_daily_bar_ts.go) | 6000 | ✅ |
| [Theme indices (THS)](https://tushare.pro/document/2?doc_id=259) | `ths_index` | [`Stock.SectorIndexTHS`](../tushare/stock_sector_index_ths.go) | 6000 | ✅ |
| [Theme prices (THS)](https://tushare.pro/document/2?doc_id=260) | `ths_daily` | [`Stock.SectorDailyBarTHS`](../tushare/stock_sector_daily_bar_ths.go) | 6000 | ✅ |
| [Theme constituents (THS)](https://tushare.pro/document/2?doc_id=261) | `ths_member` | [`Stock.SectorMemberTHS`](../tushare/stock_sector_member_ths.go) | 6000 | ✅ |
| [Theme indices (DC)](https://tushare.pro/document/2?doc_id=362) | `dc_index` | [`Stock.SectorIndexDC`](../tushare/stock_sector_index_dc.go) | 6000 | ✅ |
| [Theme constituents (DC)](https://tushare.pro/document/2?doc_id=363) | `dc_member` | [`Stock.SectorMemberDC`](../tushare/stock_sector_member_dc.go) | 6000 | ✅ |
| [Theme prices (DC)](https://tushare.pro/document/2?doc_id=382) | `dc_daily` | [`Stock.SectorDailyBarDC`](../tushare/stock_sector_daily_bar_dc.go) | 6000 | ✅ |
| [Trending stocks (THS)](https://tushare.pro/document/2?doc_id=320) | `ths_hot` | [`Stock.HotListTHS`](../tushare/stock_hot_list_ths.go) | 6000 | ✅ |
| [Theme indices (TDX)](https://tushare.pro/document/2?doc_id=376) | `tdx_index` | [`Stock.SectorIndexTDX`](../tushare/stock_sector_index_tdx.go) | 6000 | ✅ |
| [Theme constituents (TDX)](https://tushare.pro/document/2?doc_id=377) | `tdx_member` | [`Stock.SectorMemberTDX`](../tushare/stock_sector_member_tdx.go) | 6000 | ✅ |
| [Theme prices (TDX)](https://tushare.pro/document/2?doc_id=378) | `tdx_daily` | [`Stock.SectorDailyBarTDX`](../tushare/stock_sector_daily_bar_tdx.go) | 6000 | ✅ |
| [Concept constituents (KP)](https://tushare.pro/document/2?doc_id=561) | `kpl_member` | [`Stock.SectorMemberKPL`](../tushare/stock_sector_member_kpl.go) | 6000 | ✅ |
| [Price limit rankings (THS)](https://tushare.pro/document/2?doc_id=355) | `limit_list_ths` | [`Stock.DailyPriceLimitListTHS`](../tushare/stock_daily_price_limit_list_ths.go) | 8000 | ✅ |
| [Consecutive limit-up days](https://tushare.pro/document/2?doc_id=356) | `limit_step` | [`Stock.DailyPriceLimitUpLadder`](../tushare/stock_daily_price_limit_up_ladder.go) | 8000 | ✅ |
| [Leading limit-up sectors](https://tushare.pro/document/2?doc_id=357) | `limit_cpt_list` | [`Stock.DailyPriceLimitUpSectorList`](../tushare/stock_daily_price_limit_up_sector_list.go) | 8000 | ✅ |
| [Trending stocks (DC)](https://tushare.pro/document/2?doc_id=321) | `dc_hot` | [`Stock.HotListDC`](../tushare/stock_hot_list_dc.go) | 8000 | ✅ |
| [Daily active trader transactions](https://tushare.pro/document/2?doc_id=312) | `hm_detail` | [`Stock.HotMoneyDetail`](../tushare/stock_hot_money_detail.go) | 10000 | ✅ |
| [Same-day opening auction trades](https://tushare.pro/document/2?doc_id=369) | `stk_auction` | [`Stock.DailyOpeningAuction`](../tushare/stock_daily_opening_auction.go) | Separate access | ✅ |

## [ETFs](https://tushare.pro/document/2?doc_id=384)

| Dataset | TuShare API | Go method | Min. points | Status |
| --- | --- | --- | ---: | :---: |
| [ETF adjustment factors](https://tushare.pro/document/2?doc_id=199) | `fund_adj` | [`Fund.ETFAdjustmentFactor`](../tushare/fund_etf_adjustment_factor.go) | 2000 | ✅ |
| [Daily ETF price limits](https://tushare.pro/document/2?doc_id=491) | `etf_limit` | [`Fund.ETFDailyPriceLimit`](../tushare/fund_etf_daily_price_limit.go) | 2000 | ✅ |
| [ETF profiles](https://tushare.pro/document/2?doc_id=385) | `etf_basic` | [`Fund.ETFBasic`](../tushare/fund_etf_basic.go) | 5000 | ✅ |
| [Daily ETF bars](https://tushare.pro/document/2?doc_id=127) | `fund_daily` | [`Fund.ETFDailyBar`](../tushare/fund_etf_daily_bar.go) | 5000 | ✅ |
| [Technical factors (Pro)](https://tushare.pro/document/2?doc_id=359) | `fund_factor_pro` | [`Fund.ProDailyTechFactors`](../tushare/fund_pro_daily_tech_factors.go) | 5000 | ✅ |
| [ETF benchmarks](https://tushare.pro/document/2?doc_id=386) | `etf_index` | [`Fund.ETFBenchmarkIndex`](../tushare/fund_etf_benchmark_index.go) | 8000 | ✅ |
| [ETF shares and assets](https://tushare.pro/document/2?doc_id=408) | `etf_share_size` | [`Fund.ETFDailyShareSize`](../tushare/fund_etf_daily_share_size.go) | 8000 | ✅ |
| [Shanghai ETF basket constituents](https://tushare.pro/document/2?doc_id=471) | `etf_sh_cons` | [`Fund.ETFDailyPCFConstituentSH`](../tushare/fund_etf_daily_pcf_constituent_sh.go) | 8000 | ✅ |
| [Shenzhen ETF basket constituents](https://tushare.pro/document/2?doc_id=472) | `etf_sz_cons` | [`Fund.ETFDailyPCFConstituentSZ`](../tushare/fund_etf_daily_pcf_constituent_sz.go) | 8000 | ✅ |
| [Shanghai ETF creation and redemption details](https://tushare.pro/document/2?doc_id=535) | `etf_bs_sh_detail` | [`Fund.ETFDailyPCFDetailSH`](../tushare/fund_etf_daily_pcf_detail_sh.go) | 8000 | ✅ |
| [Shenzhen ETF creation and redemption details](https://tushare.pro/document/2?doc_id=536) | `etf_bs_sz_detail` | [`Fund.ETFDailyPCFDetailSZ`](../tushare/fund_etf_daily_pcf_detail_sz.go) | 8000 | ✅ |
| [Real-time ETF minute bars](https://tushare.pro/document/2?doc_id=416) | `rt_etf_min` | [`Fund.ETFRealtimeMinuteBar`](../tushare/fund_etf_realtime_minute_bar.go) | Separate access | ✅ |
| [Intraday ETF minute history](https://tushare.pro/document/2?doc_id=470) | `rt_etf_min_daily` | [`Fund.ETFRealtimeMinuteBarDaily`](../tushare/fund_etf_realtime_minute_bar_daily.go) | Separate access | ✅ |
| [Historical ETF minute bars](https://tushare.pro/document/2?doc_id=387) | `etf_mins` | [`Fund.ETFMinuteBar`](../tushare/fund_etf_minute_bar.go) | Separate access | ✅ |
| [Real-time ETF daily bars](https://tushare.pro/document/2?doc_id=400) | `rt_etf_k` | [`Fund.ETFRealtimeDailyBar`](../tushare/fund_etf_realtime_daily_bar.go) | Separate access | ✅ |
| [Same-day ETF auctions](https://tushare.pro/document/2?doc_id=493) | `etf_auction` | [`Fund.ETFDailyAuction`](../tushare/fund_etf_daily_auction.go) | Separate access | ✅ |
| [Shenzhen ETF indicative values](https://tushare.pro/document/2?doc_id=454) | `rt_etf_sz_iopv` | [`Fund.ETFRealtimeIOPVSZ`](../tushare/fund_etf_realtime_iopv_sz.go) | Separate access | ✅ |

## [Indices](https://tushare.pro/document/2?doc_id=93)

| Dataset | TuShare API | Go method | Min. points | Status |
| --- | --- | --- | ---: | :---: |
| [Weekly index bars](https://tushare.pro/document/2?doc_id=171) | `index_weekly` | [`Index.WeeklyBar`](../tushare/index_weekly_bar.go) | 600 | ✅ |
| [Monthly index bars](https://tushare.pro/document/2?doc_id=172) | `index_monthly` | [`Index.MonthlyBar`](../tushare/index_monthly_bar.go) | 600 | ✅ |
| [Shanghai and Shenzhen trading statistics](https://tushare.pro/document/2?doc_id=215) | `daily_info` | [`Index.MarketDailyTradingSummary`](../tushare/index_market_daily_trading_summary.go) | 600 | ✅ |
| [Index profiles](https://tushare.pro/document/2?doc_id=94) | `index_basic` | [`Index.Basic`](../tushare/index_basic.go) | 2000 | ✅ |
| [Daily index bars](https://tushare.pro/document/2?doc_id=95) | `index_daily` | [`Index.DailyBar`](../tushare/index_daily_bar.go) | 2000 | ✅ |
| [Constituents and weights](https://tushare.pro/document/2?doc_id=96) | `index_weight` | [`Index.MonthlyWeight`](../tushare/index_monthly_weight.go) | 2000 | ✅ |
| [Daily index fundamentals](https://tushare.pro/document/2?doc_id=128) | `index_dailybasic` | [`Index.DailyFundamentals`](../tushare/index_daily_fundamentals.go) | 2000 | ✅ |
| [Shenwan industry classifications](https://tushare.pro/document/2?doc_id=181) | `index_classify` | [`Index.IndustryClassificationSW`](../tushare/index_industry_classification_sw.go) | 2000 | ✅ |
| [Shenwan industry constituents](https://tushare.pro/document/2?doc_id=335) | `index_member_all` | [`Index.IndustryMemberSW`](../tushare/index_industry_member_sw.go) | 2000 | ✅ |
| [Shenzhen trading statistics](https://tushare.pro/document/2?doc_id=268) | `sz_daily_info` | [`Index.MarketDailyTradingSummarySZ`](../tushare/index_market_daily_trading_summary_sz.go) | 2000 | ✅ |
| [Daily Shenwan index bars](https://tushare.pro/document/2?doc_id=327) | `sw_daily` | [`Index.DailyBarSW`](../tushare/index_daily_bar_sw.go) | 5000 | ✅ |
| [CITIC industry constituents](https://tushare.pro/document/2?doc_id=373) | `ci_index_member` | [`Index.IndustryMemberCI`](../tushare/index_industry_member_ci.go) | 5000 | ✅ |
| [Daily CITIC industry bars](https://tushare.pro/document/2?doc_id=308) | `ci_daily` | [`Index.DailyBarCI`](../tushare/index_daily_bar_ci.go) | 5000 | ✅ |
| [Index technical factors (Pro)](https://tushare.pro/document/2?doc_id=358) | `idx_factor_pro` | [`Index.DailyTechnicalFactors`](../tushare/index_daily_technical_factors.go) | 5000 | ✅ |
| [Daily VIX bars](https://tushare.pro/document/2?doc_id=498) | `vix_index` | [`Index.VIXDailyBar`](../tushare/index_vix_daily_bar.go) | 5000 | ✅ |
| [Global indices](https://tushare.pro/document/2?doc_id=211) | `index_global` | [`Index.GlobalIndexDailyBar`](../tushare/index_global_index_daily_bar.go) | 6000 | ✅ |
| [Index provider announcements](https://tushare.pro/document/2?doc_id=460) | `idx_anns` | [`Index.ProviderAnnouncement`](../tushare/index_provider_announcement.go) | 6000 | ✅ |
| [Daily CITIC constituent weights](https://tushare.pro/document/2?doc_id=518) | `ci_index_weight_d` | [`Index.DailyWeightCI`](../tushare/index_daily_weight_ci.go) | 10000 | ✅ |
| [Real-time index daily bars](https://tushare.pro/document/2?doc_id=403) | `rt_idx_k` | [`Index.RealtimeDailyBar`](../tushare/index_realtime_daily_bar.go) | Separate access | ✅ |
| [Real-time index minute bars](https://tushare.pro/document/2?doc_id=420) | `rt_idx_min` | [`Index.RealtimeMinuteBar`](../tushare/index_realtime_minute_bar.go) | Separate access | ✅ |
| [Historical index minute bars](https://tushare.pro/document/2?doc_id=419) | `idx_mins` | [`Index.MinuteBar`](../tushare/index_minute_bar.go) | Separate access | ✅ |
| [Real-time Shenwan index prices](https://tushare.pro/document/2?doc_id=417) | `rt_sw_k` | [`Index.RealtimeDailyBarSW`](../tushare/index_realtime_daily_bar_sw.go) | Separate access | ✅ |
| [Historical Shenwan minute bars](https://tushare.pro/document/2?doc_id=469) | `sw_mins` | [`Index.MinuteBarSW`](../tushare/index_minute_bar_sw.go) | Separate access | ✅ |
| [Intraday index minute history](https://tushare.pro/document/2?doc_id=420) | `rt_idx_min_daily` | [`Index.RealtimeMinuteBarDaily`](../tushare/index_realtime_minute_bar_daily.go) | Separate access | ✅ |

## [Mutual funds](https://tushare.pro/document/2?doc_id=18)

| Dataset | TuShare API | Go method | Min. points | Status |
| --- | --- | --- | ---: | :---: |
| [Fund dividends](https://tushare.pro/document/2?doc_id=120) | `fund_div` | [`Fund.Dividend`](../tushare/fund_dividend.go) | 400 | ✅ |
| [Fund managers](https://tushare.pro/document/2?doc_id=208) | `fund_manager` | [`Fund.Manager`](../tushare/fund_manager.go) | 500 | ✅ |
| [Fund management companies](https://tushare.pro/document/2?doc_id=118) | `fund_company` | [`Fund.ManagementCompany`](../tushare/fund_management_company.go) | 1500 | ✅ |
| [Fund directory](https://tushare.pro/document/2?doc_id=19) | `fund_basic` | [`Fund.Basic`](../tushare/fund_basic.go) | 2000 | ✅ |
| [Shares outstanding](https://tushare.pro/document/2?doc_id=207) | `fund_share` | [`Fund.DailySharesOutstanding`](../tushare/fund_daily_shares_outstanding.go) | 2000 | ✅ |
| [Net asset values](https://tushare.pro/document/2?doc_id=119) | `fund_nav` | [`Fund.DailyNAV`](../tushare/fund_daily_nav.go) | 2000 | ✅ |
| [Fund benchmarks](https://tushare.pro/document/2?doc_id=462) | `mkt_idx_bmk` | [`Fund.BenchmarkIndex`](../tushare/fund_benchmark_index.go) | 5000 | ✅ |
| [Fund holdings](https://tushare.pro/document/2?doc_id=121) | `fund_portfolio` | [`Fund.Holding`](../tushare/fund_holding.go) | 5000 | ✅ |
| [New fund applications](https://tushare.pro/document/2?doc_id=537) | `csrc_fund_new` | [`Fund.RegistrationApplication`](../tushare/fund_registration_application.go) | 5000 | ✅ |

## [Bonds](https://tushare.pro/document/2?doc_id=184)

| Dataset | TuShare API | Go method | Min. points | Status |
| --- | --- | --- | ---: | :---: |
| [OTC bond quotes](https://tushare.pro/document/2?doc_id=322) | `bc_otcqt` | [`Bond.OTCBondQuote`](../tushare/bond_otc_bond_quote.go) | 500 | ✅ |
| [Best OTC bond quotes](https://tushare.pro/document/2?doc_id=323) | `bc_bestotcqt` | [`Bond.OTCBondBestQuote`](../tushare/bond_otc_bond_best_quote.go) | 500 | ✅ |
| [Daily convertible bond bars](https://tushare.pro/document/2?doc_id=187) | `cb_daily` | [`Bond.ConvertibleBondDailyBar`](../tushare/bond_convertible_bond_daily_bar.go) | 2000 | ✅ |
| [Convertible bond profiles](https://tushare.pro/document/2?doc_id=185) | `cb_basic` | [`Bond.ConvertibleBondBasic`](../tushare/bond_convertible_bond_basic.go) | 2000 | ✅ |
| [Convertible bond issuance](https://tushare.pro/document/2?doc_id=186) | `cb_issue` | [`Bond.ConvertibleBondIssuance`](../tushare/bond_convertible_bond_issuance.go) | 2000 | ✅ |
| [Bond conversion results](https://tushare.pro/document/2?doc_id=247) | `cb_share` | [`Bond.ConvertibleBondConversionResult`](../tushare/bond_convertible_bond_conversion_result.go) | 2000 | ✅ |
| [Convertible bond ratings](https://tushare.pro/document/2?doc_id=458) | `cb_rating` | [`Bond.ConvertibleBondRating`](../tushare/bond_convertible_bond_rating.go) | 2000 | ✅ |
| [Daily bond repo rates](https://tushare.pro/document/2?doc_id=256) | `repo_daily` | [`Bond.BondRepoDailyBar`](../tushare/bond_repo_daily_bar.go) | 2000 | ✅ |
| [Global economic events](https://tushare.pro/document/2?doc_id=233) | `eco_cal` | [`Macro.GlobalEconomicEvent`](../tushare/macro_global_economic_event.go) | 2000 | ✅ |
| [Convertible bond redemptions](https://tushare.pro/document/2?doc_id=269) | `cb_call` | [`Bond.ConvertibleBondRedemption`](../tushare/bond_convertible_bond_redemption.go) | 5000 | ✅ |
| [Convertible bond coupon rates](https://tushare.pro/document/2?doc_id=305) | `cb_rate` | [`Bond.ConvertibleBondCouponRate`](../tushare/bond_convertible_bond_coupon_rate.go) | 5000 | ✅ |
| [Top 10 convertible bond holders](https://tushare.pro/document/2?doc_id=459) | `top10_cb_holders` | [`Bond.ConvertibleBondTop10Holder`](../tushare/bond_convertible_bond_top10_holder.go) | 5000 | ✅ |
| [Block trade summary](https://tushare.pro/document/2?doc_id=271) | `bond_blk` | [`Bond.BondBlockTradeSummary`](../tushare/bond_block_trade_summary.go) | 5000 | ✅ |
| [Block trade details](https://tushare.pro/document/2?doc_id=272) | `bond_blk_detail` | [`Bond.BondBlockTradeDetail`](../tushare/bond_block_trade_detail.go) | 5000 | ✅ |
| [Convertible bond technical factors (Pro)](https://tushare.pro/document/2?doc_id=392) | `cb_factor_pro` | [`Bond.ConvertibleBondDailyTechnicalFactors`](../tushare/bond_convertible_bond_daily_technical_factors.go) | 8000 | ✅ |
| [Real-time convertible bond daily bars](https://tushare.pro/document/2?doc_id=538) | `rt_cb_k` | [`Bond.ConvertibleBondRealtimeDailyBar`](../tushare/bond_convertible_bond_realtime_daily_bar.go) | Separate access | ✅ |
| [Convertible bond conversion price changes](https://tushare.pro/document/2?doc_id=246) | `cb_price_chg` | [`Bond.ConvertibleBondConversionPriceChange`](../tushare/bond_convertible_bond_conversion_price_change.go) | Separate access | ✅ |
| [Government bond yield curve](https://tushare.pro/document/2?doc_id=201) | `yc_cb` | [`Bond.CNTreasuryYieldCurve`](../tushare/bond_cn_treasury_yield_curve.go) | Separate access | ✅ |

## [Foreign exchange](https://tushare.pro/document/2?doc_id=177)

| Dataset | TuShare API | Go method | Min. points | Status |
| --- | --- | --- | ---: | :---: |
| [CNY central parity rates](https://tushare.pro/document/2?doc_id=517) | `fx_midrate` | [`Forex.CNYCentralParityRate`](../tushare/forex_cny_central_parity_rate.go) | 2000 | ✅ |
| [Overseas currency pairs](https://tushare.pro/document/2?doc_id=178) | `fx_obasic` | [`Forex.FXBasic`](../tushare/forex_fx_basic.go) | 2000 | ✅ |
| [Daily FX bars](https://tushare.pro/document/2?doc_id=179) | `fx_daily` | [`Forex.FXDailyBar`](../tushare/forex_fx_daily_bar.go) | 2000 | ✅ |

### Official Reserves

| Dataset | TuShare API | Go method | Min. points | Status |
| --- | --- | --- | ---: | :---: |
| [Foreign exchange reserves](https://tushare.pro/document/2?doc_id=520) | `fx_reserves` | [`Macro.CNFXReserves`](../tushare/macro_cnfx_reserves.go) | 5000 | ✅ |
| [Gold reserves](https://tushare.pro/document/2?doc_id=521) | `gold_reserves` | [`Macro.CNGoldReserves`](../tushare/macro_cn_gold_reserves.go) | 5000 | ✅ |
| [Special drawing rights](https://tushare.pro/document/2?doc_id=522) | `sdr_reserves` | [`Macro.CNSDRReserves`](../tushare/macro_cnsdr_reserves.go) | 5000 | ✅ |

## [Hong Kong stocks](https://tushare.pro/document/2?doc_id=190)

| Dataset | TuShare API | Go method | Min. points | Status |
| --- | --- | --- | ---: | :---: |
| [Hong Kong stock listings](https://tushare.pro/document/2?doc_id=191) | `hk_basic` | [`Stock.HKStockBasic`](../tushare/stock_hk_stock_basic.go) | 2000 | ✅ |
| [Hong Kong trading calendar](https://tushare.pro/document/2?doc_id=250) | `hk_tradecal` | [`Stock.HKTradingCalendar`](../tushare/stock_hk_trading_calendar.go) | 2000 | ✅ |
| [Daily Hong Kong stock bars](https://tushare.pro/document/2?doc_id=192) | `hk_daily` | [`Stock.HKDailyBar`](../tushare/stock_hk_daily_bar.go) | Separate access | ✅ |
| [Adjusted Hong Kong stock prices](https://tushare.pro/document/2?doc_id=339) | `hk_daily_adj` | [`Stock.HKAdjustedDailyBar`](../tushare/stock_hk_adjusted_daily_bar.go) | Separate access | ✅ |
| [Hong Kong stock adjustment factors](https://tushare.pro/document/2?doc_id=401) | `hk_adjfactor` | [`Stock.HKAdjustmentFactor`](../tushare/stock_hk_adjustment_factor.go) | Separate access | ✅ |
| [Hong Kong stock minute bars](https://tushare.pro/document/2?doc_id=304) | `hk_mins` | [`Stock.HKMinuteBar`](../tushare/stock_hk_minute_bar.go) | Separate access | ✅ |
| [Real-time Hong Kong daily bars](https://tushare.pro/document/2?doc_id=383) | `rt_hk_k` | [`Stock.HKRealtimeDailyBar`](../tushare/stock_hk_realtime_daily_bar.go) | Separate access | ✅ |
| [Hong Kong income statements](https://tushare.pro/document/2?doc_id=389) | `hk_income` | [`Stock.HKIncomeStatement`](../tushare/stock_hk_income_statement.go) | Separate access | ✅ |
| [Hong Kong balance sheets](https://tushare.pro/document/2?doc_id=390) | `hk_balancesheet` | [`Stock.HKBalanceSheet`](../tushare/stock_hk_balance_sheet.go) | Separate access | ✅ |
| [Hong Kong cash flow statements](https://tushare.pro/document/2?doc_id=391) | `hk_cashflow` | [`Stock.HKCashFlowStatement`](../tushare/stock_hk_cash_flow_statement.go) | Separate access | ✅ |
| [Hong Kong financial indicators](https://tushare.pro/document/2?doc_id=388) | `hk_fina_indicator` | [`Stock.HKFinancialIndicators`](../tushare/stock_hk_financial_indicators.go) | Separate access | ✅ |

## [US stocks](https://tushare.pro/document/2?doc_id=251)

| Dataset | TuShare API | Go method | Min. points | Status |
| --- | --- | --- | ---: | :---: |
| [US stock listings](https://tushare.pro/document/2?doc_id=252) | `us_basic` | [`Stock.USStockBasic`](../tushare/stock_us_stock_basic.go) | 120 (trial) | ✅ |
| [US trading calendar](https://tushare.pro/document/2?doc_id=253) | `us_tradecal` | [`Stock.USTradingCalendar`](../tushare/stock_us_trading_calendar.go) | 5000 | ✅ |
| [US ETF directory](https://tushare.pro/document/2?doc_id=504) | `us_etf_basic` | [`Fund.USETFBasic`](../tushare/fund_us_etf_basic.go) | 5000 | ✅ |
| [Daily US stock bars](https://tushare.pro/document/2?doc_id=254) | `us_daily` | [`Stock.USDailyBar`](../tushare/stock_us_daily_bar.go) | Separate access | ✅ |
| [Adjusted US stock prices](https://tushare.pro/document/2?doc_id=338) | `us_daily_adj` | [`Stock.USAdjustedDailyBar`](../tushare/stock_us_adjusted_daily_bar.go) | Separate access | ✅ |
| [US stock adjustment factors](https://tushare.pro/document/2?doc_id=402) | `us_adjfactor` | [`Stock.USAdjustmentFactor`](../tushare/stock_us_adjustment_factor.go) | Separate access | ✅ |
| [Daily US ETF bars](https://tushare.pro/document/2?doc_id=506) | `us_etf_daily` | [`Fund.USETFDailyBar`](../tushare/fund_us_etf_daily_bar.go) | Separate access | ✅ |
| [US income statements](https://tushare.pro/document/2?doc_id=394) | `us_income` | [`Stock.USIncomeStatement`](../tushare/stock_us_income_statement.go) | Separate access | ✅ |
| [US balance sheets](https://tushare.pro/document/2?doc_id=395) | `us_balancesheet` | [`Stock.USBalanceSheet`](../tushare/stock_us_balance_sheet.go) | Separate access | ✅ |
| [US cash flow statements](https://tushare.pro/document/2?doc_id=396) | `us_cashflow` | [`Stock.USCashFlowStatement`](../tushare/stock_us_cash_flow_statement.go) | Separate access | ✅ |
| [US financial indicators](https://tushare.pro/document/2?doc_id=393) | `us_fina_indicator` | [`Stock.USFinancialIndicators`](../tushare/stock_us_financial_indicators.go) | Separate access | ✅ |
| [US financial futures and options positions](https://tushare.pro/document/2?doc_id=558) | `us_fut_cot_tff` | [`Futures.USFuturesOptionsPositionDetail`](../tushare/futures_us_futures_options_position_detail.go) | Separate access | ✅ |

## [Macroeconomics](https://tushare.pro/document/2?doc_id=147)

### China Macro

| Dataset | TuShare API | Go method | Min. points | Status |
| --- | --- | --- | ---: | :---: |
| [Economic release calendar](https://tushare.pro/document/2?doc_id=461) | `cn_schedule` | [`Macro.CNEconomicReleaseSchedule`](../tushare/macro_cn_economic_release_schedule.go) | 2000 | ✅ |

### China Macro / Interest Rates

| Dataset | TuShare API | Go method | Min. points | Status |
| --- | --- | --- | ---: | :---: |
| [SHIBOR](https://tushare.pro/document/2?doc_id=149) | `shibor` | [`Macro.SHIBOR`](../tushare/macro_shibor.go) | 120 | ✅ |
| [SHIBOR quotes](https://tushare.pro/document/2?doc_id=150) | `shibor_quote` | [`Macro.SHIBORQuote`](../tushare/macro_shibor_quote.go) | 120 | ✅ |
| [Loan prime rate (LPR)](https://tushare.pro/document/2?doc_id=151) | `shibor_lpr` | [`Macro.CNLPR`](../tushare/macro_cnlpr.go) | 120 (trial) | ✅ |
| [LIBOR](https://tushare.pro/document/2?doc_id=152) | `libor` | [`Macro.LIBOR`](../tushare/macro_libor.go) | 120 | ✅ |
| [HIBOR](https://tushare.pro/document/2?doc_id=153) | `hibor` | [`Macro.HIBOR`](../tushare/macro_hibor.go) | 120 | ✅ |
| [Wenzhou private lending rates](https://tushare.pro/document/2?doc_id=173) | `wz_index` | [`Macro.WenzhouPrivateLendingRate`](../tushare/macro_wenzhou_private_lending_rate.go) | 2000 | ✅ |
| [Guangzhou private lending rates](https://tushare.pro/document/2?doc_id=174) | `gz_index` | [`Macro.GuangzhouPrivateLendingRate`](../tushare/macro_guangzhou_private_lending_rate.go) | 2000 | ✅ |

### China Macro / National Accounts

| Dataset | TuShare API | Go method | Min. points | Status |
| --- | --- | --- | ---: | :---: |
| [Gross domestic product (GDP)](https://tushare.pro/document/2?doc_id=227) | `cn_gdp` | [`Macro.CNGDP`](../tushare/macro_cngdp.go) | 600 | ✅ |

### China Macro / Price Indices

| Dataset | TuShare API | Go method | Min. points | Status |
| --- | --- | --- | ---: | :---: |
| [Consumer price index (CPI)](https://tushare.pro/document/2?doc_id=228) | `cn_cpi` | [`Macro.CNCPI`](../tushare/macro_cncpi.go) | 600 | ✅ |
| [Producer price index (PPI)](https://tushare.pro/document/2?doc_id=245) | `cn_ppi` | [`Macro.CNPPI`](../tushare/macro_cnppi.go) | 600 | ✅ |

### China Macro / Finance / Money Supply

| Dataset | TuShare API | Go method | Min. points | Status |
| --- | --- | --- | ---: | :---: |
| [Monthly money supply](https://tushare.pro/document/2?doc_id=242) | `cn_m` | [`Macro.CNMonthlyMoneySupply`](../tushare/macro_cn_monthly_money_supply.go) | 600 | ✅ |

### China Macro / Finance / Social Financing

| Dataset | TuShare API | Go method | Min. points | Status |
| --- | --- | --- | ---: | :---: |
| [Monthly aggregate financing flows](https://tushare.pro/document/2?doc_id=310) | `sf_month` | [`Macro.CNMonthlySocialFinancing`](../tushare/macro_cn_monthly_social_financing.go) | 2000 | ✅ |

### China Macro / Business Sentiment

| Dataset | TuShare API | Go method | Min. points | Status |
| --- | --- | --- | ---: | :---: |
| [Purchasing managers’ index (PMI)](https://tushare.pro/document/2?doc_id=325) | `cn_pmi` | [`Macro.CNPMI`](../tushare/macro_cnpmi.go) | 5000 | ✅ |

### Global Macro / US Rates

| Dataset | TuShare API | Go method | Min. points | Status |
| --- | --- | --- | ---: | :---: |
| [Treasury yield curve](https://tushare.pro/document/2?doc_id=219) | `us_tycr` | [`Macro.USTreasuryYieldCurve`](../tushare/macro_us_treasury_yield_curve.go) | 120 | ✅ |
| [Treasury real yield curve](https://tushare.pro/document/2?doc_id=220) | `us_trycr` | [`Macro.USTreasuryRealYieldCurve`](../tushare/macro_us_treasury_real_yield_curve.go) | 120 | ✅ |
| [Treasury bill rates](https://tushare.pro/document/2?doc_id=221) | `us_tbr` | [`Macro.USTreasuryBillRate`](../tushare/macro_us_treasury_bill_rate.go) | 120 | ✅ |
| [Long-term Treasury rates](https://tushare.pro/document/2?doc_id=222) | `us_tltr` | [`Macro.USTreasuryLongTermRate`](../tushare/macro_us_treasury_long_term_rate.go) | 120 | ✅ |
| [Average long-term real Treasury rates](https://tushare.pro/document/2?doc_id=223) | `us_trltr` | [`Macro.USTreasuryLongTermRealRateAverage`](../tushare/macro_us_treasury_long_term_real_rate_average.go) | 120 | ✅ |

### Global Macro / US Sentiment

| Dataset | TuShare API | Go method | Min. points | Status |
| --- | --- | --- | ---: | :---: |
| [US purchasing managers’ index](https://tushare.pro/document/2?doc_id=524) | `us_pmi` | [`Macro.USPMI`](../tushare/macro_uspmi.go) | 5000 | ✅ |

### Global Macro / US National Accounts

| Dataset | TuShare API | Go method | Min. points | Status |
| --- | --- | --- | ---: | :---: |
| [US labor market indicators](https://tushare.pro/document/2?doc_id=526) | `us_unemployment` | [`Macro.USLaborMarketIndicators`](../tushare/macro_us_labor_market_indicators.go) | 5000 | ✅ |
| [Monthly US retail sales changes](https://tushare.pro/document/2?doc_id=527) | `us_rs` | [`Macro.USRetailSalesMoM`](../tushare/macro_us_retail_sales_mo_m.go) | 5000 | ✅ |
| [US housing starts](https://tushare.pro/document/2?doc_id=528) | `us_hs` | [`Macro.USHousingStarts`](../tushare/macro_us_housing_starts.go) | 5000 | ✅ |
| [US building permits](https://tushare.pro/document/2?doc_id=531) | `us_bp` | [`Macro.USBuildingPermits`](../tushare/macro_us_building_permits.go) | 5000 | ✅ |
| [US job openings and labor turnover](https://tushare.pro/document/2?doc_id=533) | `us_job_offers` | [`Macro.USJOLTS`](../tushare/macro_usjolts.go) | 5000 | ✅ |

### Global Macro / US Price Indices

| Dataset | TuShare API | Go method | Min. points | Status |
| --- | --- | --- | ---: | :---: |
| [US producer price index](https://tushare.pro/document/2?doc_id=532) | `us_ppi` | [`Macro.USPPI`](../tushare/macro_usppi.go) | 5000 | ✅ |

### Global Macro / Korea

| Dataset | TuShare API | Go method | Min. points | Status |
| --- | --- | --- | ---: | :---: |
| [Korean stock market trends](https://tushare.pro/document/2?doc_id=509) | `stk_trend_kofia` | [`Macro.KRStockMarketTrend`](../tushare/macro_kr_stock_market_trend.go) | 5000 | ✅ |
| [Stock market funding](https://tushare.pro/document/2?doc_id=510) | `stk_funding_kofia` | [`Macro.KRStockMarketFunding`](../tushare/macro_kr_stock_market_funding.go) | 5000 | ✅ |
| [Assets by fund management company](https://tushare.pro/document/2?doc_id=511) | `fund_aum_amc_kofia` | [`Macro.KRFundAUMByCompany`](../tushare/macro_kr_fund_aum_by_company.go) | 5000 | ✅ |
| [Assets by investment type](https://tushare.pro/document/2?doc_id=512) | `fund_aum_type_kofia` | [`Macro.KRFundAUMByAssetType`](../tushare/macro_kr_fund_aum_by_asset_type.go) | 5000 | ✅ |
| [Fund flows](https://tushare.pro/document/2?doc_id=513) | `fund_flow_kofia` | [`Macro.KRFundFlow`](../tushare/macro_kr_fund_flow.go) | 5000 | ✅ |
| [Money market fund assets](https://tushare.pro/document/2?doc_id=514) | `fund_mmf_kofia` | [`Macro.KRMoneyMarketFundAUM`](../tushare/macro_kr_money_market_fund_aum.go) | 5000 | ✅ |
| [Overseas fund assets](https://tushare.pro/document/2?doc_id=516) | `fund_overseas_kofia` | [`Macro.KROverseasFundAUM`](../tushare/macro_kr_overseas_fund_aum.go) | 5000 | ✅ |
| [Fund sales by distribution channel](https://tushare.pro/document/2?doc_id=515) | `fund_sales_kofia` | [`Macro.KRFundSalesByChannel`](../tushare/macro_kr_fund_sales_by_channel.go) | 5000 | ✅ |

## [LLM corpus](https://tushare.pro/document/2?doc_id=142)

| Dataset | TuShare API | Go method | Min. points | Status |
| --- | --- | --- | ---: | :---: |
| [Financial technology award winners](https://tushare.pro/document/2?doc_id=534) | `fintech_award` | [`Corpus.FinTechAward`](../tushare/corpus_fin_tech_award.go) | Free | ✅ |
| [National policy documents](https://tushare.pro/document/2?doc_id=406) | `npr` | [`Corpus.NationalPolicy`](../tushare/corpus_national_policy.go) | Separate access | ✅ |
| [Broker research reports](https://tushare.pro/document/2?doc_id=415) | `research_report` | [`Corpus.BrokerResearchReport`](../tushare/corpus_broker_research_report.go) | Separate access | ✅ |
| [PBOC monetary policy reports](https://tushare.pro/document/2?doc_id=465) | `monetary_policy` | [`Corpus.MonetaryPolicyReport`](../tushare/corpus_monetary_policy_report.go) | Separate access | ✅ |
| [News briefs](https://tushare.pro/document/2?doc_id=143) | `news` | [`Corpus.NewsFlash`](../tushare/corpus_news_flash.go) | Separate access | ✅ |
| [Long-form news](https://tushare.pro/document/2?doc_id=195) | `major_news` | [`Corpus.NewsArticle`](../tushare/corpus_news_article.go) | Separate access | ✅ |
| [CCTV evening news transcripts](https://tushare.pro/document/2?doc_id=154) | `cctv_news` | [`Corpus.CCTVNewsTranscript`](../tushare/corpus_cctv_news_transcript.go) | Separate access | ✅ |
| [Listed company announcements](https://tushare.pro/document/2?doc_id=176) | `anns_d` | [`Corpus.CompanyAnnouncement`](../tushare/corpus_company_announcement.go) | Separate access | ✅ |
| [Shanghai exchange investor Q&A](https://tushare.pro/document/2?doc_id=366) | `irm_qa_sh` | [`Corpus.InvestorQASSE`](../tushare/corpus_investor_qa_sse.go) | Separate access | ✅ |
| [Shenzhen exchange investor Q&A](https://tushare.pro/document/2?doc_id=367) | `irm_qa_sz` | [`Corpus.InvestorQASZSE`](../tushare/corpus_investor_qa_szse.go) | Separate access | ✅ |
| [Global AI supply chain indicator directory](https://tushare.pro/document/2?doc_id=550) | `aichain_ind` | [`Corpus.AIIndustryChainIndicatorList`](../tushare/corpus_ai_industry_chain_indicator_list.go) | Separate access | ✅ |
| [Global AI supply chain data](https://tushare.pro/document/2?doc_id=551) | `aichain_data` | [`Corpus.AIIndustryChainIndicatorValue`](../tushare/corpus_ai_industry_chain_indicator_value.go) | Separate access | ✅ |

## [Futures](https://tushare.pro/document/2?doc_id=134)

| Dataset | TuShare API | Go method | Min. points | Status |
| --- | --- | --- | ---: | :---: |
| [Futures contracts](https://tushare.pro/document/2?doc_id=135) | `fut_basic` | [`Futures.FuturesContractBasic`](../tushare/futures_contract_basic.go) | 2000 | ✅ |
| [Futures trading calendar](https://tushare.pro/document/2?doc_id=467) | `fut_trade_cal` | [`Futures.FuturesTradingCalendar`](../tushare/futures_trading_calendar.go) | 2000 | ✅ |
| [Daily futures bars](https://tushare.pro/document/2?doc_id=138) | `fut_daily` | [`Futures.FuturesDailyBar`](../tushare/futures_daily_bar.go) | 2000 | ✅ |
| [Adjusted futures prices](https://tushare.pro/document/2?doc_id=492) | `fut_daily_adj` | [`Futures.FuturesAdjustedDailyBar`](../tushare/futures_adjusted_daily_bar.go) | 5000 | ✅ |
| [Futures adjustment factors](https://tushare.pro/document/2?doc_id=499) | `fut_adjfactor` | [`Futures.FuturesAdjustmentFactor`](../tushare/futures_adjustment_factor.go) | 5000 | ✅ |
| [Daily warehouse receipts](https://tushare.pro/document/2?doc_id=140) | `fut_wsr` | [`Futures.FuturesDailyWarehouseReceipt`](../tushare/futures_daily_warehouse_receipt.go) | 2000 | ✅ |
| [Daily futures settlement parameters](https://tushare.pro/document/2?doc_id=141) | `fut_settle` | [`Futures.FuturesDailySettlementParams`](../tushare/futures_daily_settlement_params.go) | 2000 | ✅ |
| [Daily futures position rankings](https://tushare.pro/document/2?doc_id=139) | `fut_holding` | [`Futures.FuturesDailyPositionRanking`](../tushare/futures_daily_position_ranking.go) | 2000 | ✅ |
| [Daily Nanhua futures index bars](https://tushare.pro/document/2?doc_id=468) | `fut_index_daily` | [`Futures.FuturesIndexDailyBarNH`](../tushare/futures_index_daily_bar_nh.go) | 2000 | ✅ |
| [Weekly futures exchange inventory](https://tushare.pro/document/2?doc_id=495) | `fut_inv_weekly` | [`Futures.FuturesWeeklyInventory`](../tushare/futures_weekly_inventory.go) | 5000 | ✅ |
| [Expiring standard warehouse receipts](https://tushare.pro/document/2?doc_id=496) | `fut_rcpt_mat` | [`Futures.FuturesWarehouseReceiptMaturity`](../tushare/futures_warehouse_receipt_maturity.go) | 5000 | ✅ |
| [Zhengzhou futures trading parameters](https://tushare.pro/document/2?doc_id=497) | `fut_trade_param` | [`Futures.FuturesTradingParamsCZCE`](../tushare/futures_trading_params_czce.go) | 5000 | ✅ |
| [CFFEX trading parameters](https://tushare.pro/document/2?doc_id=500) | `fut_trade_param_cfx` | [`Futures.FuturesTradingParamsCFFEX`](../tushare/futures_trading_params_cffex.go) | 5000 | ✅ |
| [Guangzhou futures trading parameters](https://tushare.pro/document/2?doc_id=501) | `fut_trade_param_gfe` | [`Futures.FuturesTradingParamsGFEX`](../tushare/futures_trading_params_gfex.go) | 5000 | ✅ |
| [Dalian futures trading parameters](https://tushare.pro/document/2?doc_id=502) | `fut_trade_param_dce` | [`Futures.FuturesTradingParamsDCE`](../tushare/futures_trading_params_dce.go) | 5000 | ✅ |
| [Main and continuous futures contracts](https://tushare.pro/document/2?doc_id=189) | `fut_mapping` | [`Futures.FuturesContractMapping`](../tushare/futures_contract_mapping.go) | 2000 | ✅ |
| [Weekly futures trading report](https://tushare.pro/document/2?doc_id=216) | `fut_weekly_detail` | [`Futures.FuturesWeeklyTradingReport`](../tushare/futures_weekly_trading_report.go) | 600 | ✅ |
| [Futures price limits](https://tushare.pro/document/2?doc_id=368) | `ft_limit` | [`Futures.FuturesDailyPriceLimit`](../tushare/futures_daily_price_limit.go) | 5000 | ✅ |
| [Real-time futures minute bars](https://tushare.pro/document/2?doc_id=340) | `rt_fut_min` | [`Futures.FuturesRealtimeMinuteBar`](../tushare/futures_realtime_minute_bar.go) | Separate access | ✅ |
| [Historical futures minute bars](https://tushare.pro/document/2?doc_id=313) | `ft_mins` | [`Futures.FuturesMinuteBar`](../tushare/futures_minute_bar.go) | Separate access | ✅ |

## [Spot](https://tushare.pro/document/2?doc_id=283)

| Dataset | TuShare API | Go method | Min. points | Status |
| --- | --- | --- | ---: | :---: |
| [Shanghai Gold Exchange products](https://tushare.pro/document/2?doc_id=284) | `sge_basic` | [`Spot.SpotBasicSGE`](../tushare/spot_basic_sge.go) | 5000 | ✅ |
| [Daily Shanghai spot gold prices](https://tushare.pro/document/2?doc_id=285) | `sge_daily` | [`Spot.SpotDailyBarSGE`](../tushare/spot_daily_bar_sge.go) | 2000 | ✅ |

## [Options](https://tushare.pro/document/2?doc_id=157)

| Dataset | TuShare API | Go method | Min. points | Status |
| --- | --- | --- | ---: | :---: |
| [Option products](https://tushare.pro/document/2?doc_id=542) | `opt_undl` | [`Options.OptionProduct`](../tushare/options_product.go) | 5000 | ✅ |
| [Option contracts](https://tushare.pro/document/2?doc_id=158) | `opt_basic` | [`Options.OptionContractBasic`](../tushare/options_contract_basic.go) | 5000 | ✅ |
| [Daily option bars](https://tushare.pro/document/2?doc_id=159) | `opt_daily` | [`Options.OptionDailyBar`](../tushare/options_daily_bar.go) | 2000 | ✅ |
| [Daily option risk indicators](https://tushare.pro/document/2?doc_id=543) | `opt_factor` | [`Options.OptionDailyRiskIndicators`](../tushare/options_daily_risk_indicators.go) | 6000 | ✅ |
| [Daily option trading report](https://tushare.pro/document/2?doc_id=544) | `opt_mkt_d` | [`Options.OptionDailyTradingReport`](../tushare/options_daily_trading_report.go) | 6000 | ✅ |
| [Monthly option trading report](https://tushare.pro/document/2?doc_id=545) | `opt_mkt_m` | [`Options.OptionMonthlyTradingReport`](../tushare/options_monthly_trading_report.go) | 6000 | ✅ |
| [Option trading by institution](https://tushare.pro/document/2?doc_id=546) | `opt_vol_org` | [`Options.OptionDailyBrokerVolumeRanking`](../tushare/options_daily_broker_volume_ranking.go) | 6000 | ✅ |
| [Option positions by institution](https://tushare.pro/document/2?doc_id=547) | `opt_oi_org` | [`Options.OptionDailyBrokerOpenInterestRanking`](../tushare/options_daily_broker_open_interest_ranking.go) | 6000 | ✅ |
| [Option position rankings](https://tushare.pro/document/2?doc_id=548) | `opt_rank_org` | [`Options.OptionDailyMemberRanking`](../tushare/options_daily_member_ranking.go) | 6000 | ✅ |
| [Historical option minute bars](https://tushare.pro/document/2?doc_id=341) | `opt_mins` | [`Options.OptionMinuteBar`](../tushare/options_minute_bar.go) | Separate access | ✅ |

## [Factors](https://tushare.pro/document/2?doc_id=485)

| Dataset | TuShare API | Go method | Min. points | Status |
| --- | --- | --- | ---: | :---: |
| [Factor directory](https://tushare.pro/document/2?doc_id=486) | `factor_list` | [`Stock.FactorList`](../tushare/stock_factor_list.go) | Separate access | ✅ |
| [Factor data](https://tushare.pro/document/2?doc_id=490) | `factor_value` | [`Stock.FactorValue`](../tushare/stock_factor_value.go) | Separate access (trial at 5000 points) | ✅ |

## Excluded endpoints

As of 2026-12-29, **15 entries** in the [TuShare directory](https://tushare.pro/document/2) have no corresponding Go method. Counts refer to documentation pages. Two pages can describe different uses of the same method. Select a dataset for details.

[Points unspecified (8)](#points-unspecified) · [No HTTP endpoint (3)](#no-http-endpoint) · [Discontinued (4)](#discontinued)

### Points unspecified

These pages do not specify a numeric threshold. Check with TuShare for account access.

| Category | Dataset | TuShare API | Points |
| --- | --- | --- | --- |
| Stocks | [Former stock names](https://tushare.pro/document/2?doc_id=100) | `namechange` | Unspecified |
| Stocks | [Top 10 Stock Connect trades](https://tushare.pro/document/2?doc_id=48) | `hsgt_top10` | Unspecified |
| Futures | [Weekly and monthly futures bars](https://tushare.pro/document/2?doc_id=337) | `fut_weekly_monthly` | Unspecified |
| Macro | [US core PCE price index](https://tushare.pro/document/2?doc_id=530) | `us_pce` | Unspecified |
| Portfolios | [List portfolios](https://tushare.pro/document/2?doc_id=446) | `p_list` | Unspecified |
| Portfolios | [Query portfolio holdings](https://tushare.pro/document/2?doc_id=449) | `p_get` | Unspecified |
| Portfolios | [Save portfolio](https://tushare.pro/document/2?doc_id=445) | `p_save` | Unspecified |
| Portfolios | [Delete portfolio](https://tushare.pro/document/2?doc_id=447) | `p_delete` | Unspecified |

### No HTTP endpoint

TuShare provides these datasets through other channels.

| Category | Dataset | TuShare API | Available via |
| --- | --- | --- | --- |
| Stocks | [Adjusted A-share prices](https://tushare.pro/document/2?doc_id=146) | `pro_bar` | Calculated in the Python SDK |
| Stocks | [General market data](https://tushare.pro/document/2?doc_id=109) | `pro_bar` | Python SDK |
| Futures | [Historical futures tick data](https://tushare.pro/document/2?doc_id=314) | — | CSV files only |

### Discontinued

TuShare marks these datasets as discontinued. The links are provided for historical reference.

| Category | Dataset | TuShare API | Status |
| --- | --- | --- | --- |
| Stocks | [Stock account openings](https://tushare.pro/document/2?doc_id=164) | `stk_account` | Discontinued |
| Stocks | [Securities refinancing summary](https://tushare.pro/document/2?doc_id=332) | `slb_sec` | Discontinued |
| Stocks | [Securities refinancing details](https://tushare.pro/document/2?doc_id=333) | `slb_sec_detail` | Discontinued |
| Stocks | [Market maker borrowing summary](https://tushare.pro/document/2?doc_id=334) | `slb_len_mm` | Discontinued |
